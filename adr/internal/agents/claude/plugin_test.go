package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const fakeClaude = "ADR_TEST_FAKE_CLAUDE"

// The test binary stands in for claude: it runs on every platform.
func TestMain(m *testing.M) {
	switch os.Getenv(fakeClaude) {
	case "":
		os.Exit(m.Run())
	case "ok":
		_, _ = os.Stdout.WriteString(strings.Join(os.Args[1:], ","))
	default:
		_, _ = os.Stdout.WriteString("Working...\n")
		_, _ = os.Stderr.WriteString("no such plugin\n  try another\n")
		os.Exit(3)
	}
}

func putOnPath(t *testing.T) {
	t.Helper()
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	name := claude
	if runtime.GOOS == "windows" {
		name = "claude.exe"
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), binary, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

func TestRun(t *testing.T) {
	for _, tt := range []struct{ name, mode, want, wantErr string }{
		{name: "success", mode: "ok", want: "plugin,list"},
		{name: "failure", mode: "fail", wantErr: "claude plugin list: exit status 3: no such plugin try another"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			putOnPath(t)
			t.Setenv(fakeClaude, tt.mode)
			got, err := Run(exec.Command(claude, "plugin", "list"))
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if string(got) != tt.want || gotErr != tt.wantErr {
				t.Fatalf("Run = %q, %q, want %q, %q", got, gotErr, tt.want, tt.wantErr)
			}
		})
	}
}

func TestRun_noClaude(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := Run(exec.Command(claude, "plugin", "list")); err == nil || !strings.Contains(err.Error(), "claude") {
		t.Fatalf("err = %v, want one that names claude", err)
	}
}

const (
	own          = "0.2.0"
	required     = 2
	scopeProject = "--scope=project"
	github       = `"source": "github", "repo": "sviatsviatsviat/opinionated"`
)

var errFake = errors.New("fake error")

func newPlugin(run func(*exec.Cmd) ([]byte, error), settings string) Plugin {
	return Plugin{
		Run:         run,
		Version:     func() (string, error) { return own, nil },
		Marketplace: required,
		// Enough for the versions of these tests, which have the same shape.
		IsOlder: func(version, than string) bool { return version < than },
		ReadSettings: func() ([]byte, error) {
			if settings == "" {
				return nil, fs.ErrNotExist
			}
			return []byte(settings), nil
		},
	}
}

func recorder(calls *[]string, failing int) func(*exec.Cmd) ([]byte, error) {
	return func(command *exec.Cmd) ([]byte, error) {
		*calls = append(*calls, strings.Join(command.Args, " "))
		if len(*calls) == failing+1 {
			return nil, errFake
		}
		return []byte("done\n"), nil
	}
}

func claudePlugin(args ...string) string {
	return strings.Join(append([]string{"claude", "plugin"}, args...), " ")
}

func list(items ...string) string {
	return fmt.Sprintf("[%s]", strings.Join(items, ","))
}

func pinned(source string) string {
	return fmt.Sprintf(`{"extraKnownMarketplaces": {"opinionated": {"source": {%s}}}}`, source)
}

func tagged(n int) string {
	return fmt.Sprintf("sviatsviatsviat/opinionated@marketplace/v%d", n)
}

func TestInstall(t *testing.T) {
	all := []string{
		claudePlugin("marketplace", "add", tagged(required), scopeProject),
		claudePlugin("install", "adr@opinionated", scopeProject),
		claudePlugin("update", "adr@opinionated", scopeProject),
	}
	// The command that fails, len(all) for none.
	for failing := range len(all) + 1 {
		t.Run(strconv.Itoa(failing), func(t *testing.T) {
			var calls []string
			err := newPlugin(recorder(&calls, failing), "").Install()
			if (err != nil) != (failing < len(all)) || !slices.Equal(calls, all[:min(failing+1, len(all))]) {
				t.Errorf("err = %v, ran %q, want a failure of command %d among %q", err, calls, failing, all)
			}
		})
	}
}

func TestInstall_pin(t *testing.T) {
	marketplaceAt := func(ref string) string { return pinned(fmt.Sprintf(`%s, "ref": %q`, github, ref)) }
	for _, tt := range []struct {
		name, settings, wantSource, wantErr string
	}{
		{name: "no settings", wantSource: tagged(required)},
		{name: "no marketplace", settings: `{"enabledPlugins": {"adr@opinionated": true}}`, wantSource: tagged(required)},
		{name: "a pin to a release of changelog", settings: marketplaceAt("changelog/v0.3.0"), wantSource: tagged(required)},
		{name: "no pin", settings: pinned(github), wantSource: tagged(required)},
		{name: "the required pin", settings: marketplaceAt("marketplace/v2"), wantSource: tagged(required)},
		{name: "a newer pin stays", settings: marketplaceAt("marketplace/v3"), wantSource: tagged(required + 1)},
		{name: "a much newer pin stays", settings: marketplaceAt("marketplace/v10"), wantSource: tagged(10)},
		{name: "an older pin moves", settings: marketplaceAt("marketplace/v1"), wantSource: tagged(required)},
		{name: "a branch stays", settings: marketplaceAt("main"), wantSource: "sviatsviatsviat/opinionated@main"},
		{name: "a pin that is no number stays", settings: marketplaceAt("marketplace/vnext"), wantSource: "sviatsviatsviat/opinionated@marketplace/vnext"},
		{name: "another repository stays", settings: pinned(`"source": "github", "repo": "someone/opinionated"`), wantSource: "someone/opinionated"},
		{name: "another repository with a release tag stays", settings: pinned(`"source": "github", "repo": "someone/opinionated", "ref": "changelog/v0.1.0"`), wantSource: "someone/opinionated@changelog/v0.1.0"},
		{name: "a git url stays", settings: pinned(`"source": "git", "url": "https://example.com/o.git", "ref": "adr/v0.1.0"`), wantSource: "https://example.com/o.git#adr/v0.1.0"},
		{name: "a git url without a ref stays", settings: pinned(`"source": "git", "url": "https://example.com/o.git"`), wantSource: "https://example.com/o.git"},
		{name: "a directory stays", settings: pinned(`"source": "directory", "path": "/src/opinionated"`), wantSource: "/src/opinionated"},
		{name: "a url stays", settings: pinned(`"source": "url", "url": "https://example.com/marketplace.json"`), wantSource: "https://example.com/marketplace.json"},
		{name: "a source of another kind is left to claude", settings: pinned(`"source": "npm", "package": "opinionated"`)},
		{name: "settings that are no JSON", settings: "{", wantErr: ".claude/settings.json: "},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			err := newPlugin(recorder(&calls, -1), tt.settings).Install()
			if tt.wantErr != "" {
				if err == nil || !strings.HasPrefix(err.Error(), tt.wantErr) || len(calls) != 0 {
					t.Fatalf("err = %v, ran %q, want %q... and no commands", err, calls, tt.wantErr)
				}
				return
			}
			want := []string{claudePlugin("install", "adr@opinionated", scopeProject), claudePlugin("update", "adr@opinionated", scopeProject)}
			if tt.wantSource != "" {
				want = slices.Insert(want, 0, claudePlugin("marketplace", "add", tt.wantSource, scopeProject))
			}
			if err != nil || !slices.Equal(calls, want) {
				t.Fatalf("err = %v, ran %q, want no error and %q", err, calls, want)
			}
		})
	}
}

func TestInstall_refusesAnOption(t *testing.T) {
	for _, tt := range []struct{ name, source, want string }{
		{name: "github", source: `"source": "github", "repo": "--scope=user"`, want: "--scope=user"},
		{name: "github with a ref", source: `"source": "github", "repo": "-x", "ref": "main"`, want: "-x@main"},
		{name: "git", source: `"source": "git", "url": "--upload-pack=x", "ref": "v1"`, want: "--upload-pack=x#v1"},
		{name: "url", source: `"source": "url", "url": "-o"`, want: "-o"},
		{name: "directory", source: `"source": "directory", "path": "-dir"`, want: "-dir"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			err := newPlugin(recorder(&calls, -1), pinned(tt.source)).Install()
			want := fmt.Sprintf(`.claude/settings.json: the source of the opinionated marketplace starts with "-": %q`, tt.want)
			if err == nil || err.Error() != want || len(calls) != 0 {
				t.Fatalf("err = %v, ran %q, want %q and no commands", err, calls, want)
			}
		})
	}
}

func TestInstall_unreadableSettings(t *testing.T) {
	p := newPlugin(func(*exec.Cmd) ([]byte, error) { t.Error("claude ran"); return nil, nil }, "")
	p.ReadSettings = func() ([]byte, error) { return nil, errFake }
	if err := p.Install(); !errors.Is(err, errFake) {
		t.Fatalf("err = %v, want %v", err, errFake)
	}
}

func TestCheck(t *testing.T) {
	listing := func(version, scope string, enabled bool, path string) string {
		return fmt.Sprintf(`{"id": "adr@opinionated", "version": %q, "scope": %q, "enabled": %t, "projectPath": %s}`, version, scope, enabled, strconv.Quote(path))
	}
	for _, tt := range []struct {
		name, want, wantErr string
		plugins             func(here string) string
		claudeErr           error
	}{
		{name: "the plugin of this version", plugins: func(here string) string { return list(listing(own, "project", true, here)) }, want: own},
		{name: "a plugin for all projects", plugins: func(string) string { return list(listing(own, "user", true, "")) }, want: own},
		{name: "a newer plugin", plugins: func(here string) string { return list(listing("0.9.0", "project", true, here)) },
			want: "0.9.0, newer than adr 0.2.0, which can be updated"},
		{name: "an older plugin", plugins: func(here string) string { return list(listing("0.1.0", "project", true, here)) },
			wantErr: "the Claude Code plugin is 0.1.0 but adr is 0.2.0; use: adr install claude"},
		{name: "an older plugin for all projects first", plugins: func(here string) string {
			return list(listing("0.1.0", "user", true, ""), listing(own, "project", true, here))
		}, wantErr: "but adr is 0.2.0; use: adr install claude, then: claude plugin update adr@opinionated --scope=user"},
		{name: "a disabled plugin", plugins: func(here string) string { return list(listing(own, "project", false, here)) },
			wantErr: "the Claude Code plugin is disabled; enable it with: claude plugin enable adr@opinionated"},
		{name: "another plugin", plugins: func(string) string { return `[{"id": "changelog@opinionated", "version": "0.2.0", "enabled": true}]` },
			wantErr: "the Claude Code plugin is not installed for this directory; install it with: adr install claude"},
		{name: "the plugin of another project", plugins: func(here string) string {
			return list(listing(own, "project", true, filepath.Join(here, "other")))
		},
			wantErr: "is not installed for this directory"},
		{name: "the plugin of a deleted project", plugins: func(here string) string {
			return list(listing(own, "project", true, filepath.Join(here, "gone")))
		},
			wantErr: "is not installed for this directory"},
		{name: "a failing claude", plugins: func(string) string { return "" }, claudeErr: errFake,
			wantErr: "the Claude Code plugin cannot be checked (fake error); make sure that claude runs, then use: adr install claude"},
		{name: "a list that is not JSON", plugins: func(string) string { return "none" },
			wantErr: "the Claude Code plugin cannot be checked (claude plugin list --json: "},
	} {
		t.Run(tt.name, func(t *testing.T) {
			here := t.TempDir()
			if err := os.Mkdir(filepath.Join(here, "other"), 0o750); err != nil {
				t.Fatal(err)
			}
			t.Chdir(here)
			var asked []string
			run := func(command *exec.Cmd) ([]byte, error) {
				asked = append(asked, strings.Join(command.Args, " "))
				return []byte(tt.plugins(here)), tt.claudeErr
			}
			got, err := newPlugin(run, "").Check()
			if !slices.Equal(asked, []string{claudePlugin("list", "--json")}) {
				t.Errorf("ran %q", asked)
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want one with %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("Check = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestCheck_badManifest(t *testing.T) {
	p := newPlugin(func(*exec.Cmd) ([]byte, error) { t.Error("claude ran"); return nil, nil }, "")
	p.Version = func() (string, error) { return "", &json.SyntaxError{} }
	if _, err := p.Check(); err == nil {
		t.Fatal("Check succeeded without a version")
	}
}
