package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const (
	checkCmd   = "check"
	scopesFlag = "--scopes="
	formText   = `commit message: subject "Add a rule" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`
	typeText   = `commit message: type must be "feat", "fix", "refactor", "test", "docs" or "chore", not "feature"`
	scopeText  = `commit message: scope must be "hook" or "ci", not "web"`
	periodText = "commit message: subject must not end with a period"
	scopesErr  = "conventional-commits: error: --scopes needs at least one name and no empty names\n"
)

func runWith(message string, args ...string) (stdout, stderr string, code int) {
	var out, errOut bytes.Buffer
	code = run(args, environment{stdin: strings.NewReader(message), stdout: &out, stderr: &errOut})
	return out.String(), errOut.String(), code
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name, message string
		args          []string
		wantOut       string
		wantStatus    int
	}{
		{name: "a known scope after comments and blank lines", message: "# comment\n\nfeat(hook): add a rule\n\nBody.\n", args: []string{checkCmd, scopesFlag + "hook,ci"}},
		{name: "no scope and a breaking marker", message: "refactor!: drop the option", args: []string{checkCmd, scopesFlag + "hook,ci"}},
		{name: "a breaking marker after a scope", message: "feat(hook)!: add a rule", args: []string{checkCmd, scopesFlag + "hook"}},
		{name: "any scope without the flag", message: "fix(anything)!: keep it\n", args: []string{checkCmd}},
		{name: "Windows line endings", message: "docs: say why\r\n\r\nBody\r\n", args: []string{checkCmd}},
		{name: "a repeated flag", message: "feat(ci): add a rule", args: []string{checkCmd, scopesFlag + "hook", scopesFlag + "ci"}},
		{name: "git wrote the subject", message: "fixup! add a rule\n", args: []string{checkCmd}},
		{name: "not a conventional commit", message: "Add a rule\n", args: []string{checkCmd}, wantOut: formText + "\n", wantStatus: 1},
		{name: "an empty message", message: "", args: []string{checkCmd}, wantOut: `commit message: subject "" must be "<type>: <subject>" or "<type>(<scope>): <subject>"` + "\n", wantStatus: 1},
		{name: "nothing but comments", message: "\n# feat: a comment\n", args: []string{checkCmd}, wantOut: `commit message: subject "" must be "<type>: <subject>" or "<type>(<scope>): <subject>"` + "\n", wantStatus: 1},
		{name: "a form problem comes alone", message: "feat(web) add a page.\n", args: []string{checkCmd, scopesFlag + "hook"}, wantOut: `commit message: subject "feat(web) add a page." must be "<type>: <subject>" or "<type>(<scope>): <subject>"` + "\n", wantStatus: 1},
		{name: "every problem of one subject", message: "feature(web): add a page. \n", args: []string{checkCmd, scopesFlag + "hook,ci"}, wantOut: typeText + "\n" + scopeText + "\n" + periodText + "\n", wantStatus: 1},
		{name: "a period only", message: "feat: add a page.\n", args: []string{checkCmd}, wantOut: periodText + "\n", wantStatus: 1},
		{name: "a scope outside the list", message: "feat(web): add a page", args: []string{checkCmd, scopesFlag + "hook,ci"}, wantOut: scopeText + "\n", wantStatus: 1},
		{name: "a hand-written merge", message: "Merge branch handling into core\n", args: []string{checkCmd}, wantOut: `commit message: subject "Merge branch handling into core" must be "<type>: <subject>" or "<type>(<scope>): <subject>"` + "\n", wantStatus: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runWith(tt.message, tt.args...)
			if stdout != tt.wantOut || stderr != "" || code != tt.wantStatus {
				t.Errorf("stdout = %q, stderr = %q, exit %d; want %q, no stderr, exit %d", stdout, stderr, code, tt.wantOut, tt.wantStatus)
			}
		})
	}
}

func TestCheck_scopesUsageErrors(t *testing.T) {
	for _, flags := range [][]string{{scopesFlag}, {"--scopes=a,,b"}, {"--scopes=,a"}, {"--scopes=a,"}, {"--scopes=a", scopesFlag}} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			stdout, stderr, code := runWith("feat(a): add a rule", append([]string{checkCmd}, flags...)...)
			if stdout != "" || stderr != scopesErr || code != 1 {
				t.Errorf("stdout = %q, stderr = %q, exit %d; want the usage error and exit 1", stdout, stderr, code)
			}
		})
	}
}

func TestVersionAndHelp(t *testing.T) {
	stdout, _, code := runWith("", "version")
	if code != 0 || !strings.HasPrefix(stdout, "v") {
		t.Fatalf("version printed %q, exit %d", stdout, code)
	}
	stdout, _, code = runWith("", "help", checkCmd)
	if code != 0 || !strings.Contains(stdout, "Usage: conventional-commits check") || !strings.Contains(stdout, "--scopes") {
		t.Fatalf("help check printed %q, exit %d", stdout, code)
	}
	stdout, _, code = runWith("", "help")
	if code != 0 || !strings.Contains(stdout, "Usage: conventional-commits <command>") || !strings.Contains(stdout, `exec conventional-commits check --scopes=ci,deps,agents <"$1"`) {
		t.Fatalf("help printed %q, exit %d", stdout, code)
	}
}

func TestUsageError(t *testing.T) {
	_, stderr, code := runWith("", "frobnicate")
	if code != 1 || !strings.HasPrefix(stderr, "conventional-commits: error: ") {
		t.Fatalf("stderr = %q, exit %d, want a conventional-commits: error: and exit 1", stderr, code)
	}
}

// The skill lists the types for the agent that writes the message, so it must
// list the ones check accepts, which check names when it refuses a type.
func TestSkill_listsTheAcceptedTypes(t *testing.T) {
	stdout, _, _ := runWith("feature: add a rule", checkCmd)
	accepted := regexp.MustCompile(`"(\w+)"`).FindAllStringSubmatch(strings.SplitN(stdout, " not ", 2)[0], -1)
	skill, err := os.ReadFile("plugin/skills/conventional-commits/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile("(?m)^- Types: .*$").FindString(string(skill))
	listed := regexp.MustCompile("`(\\w+)`").FindAllStringSubmatch(line, -1)
	if len(accepted) == 0 || len(listed) != len(accepted) {
		t.Fatalf("the skill lists %d types in %q, check accepts %d in %q", len(listed), line, len(accepted), stdout)
	}
	for i, m := range accepted {
		if listed[i][1] != m[1] {
			t.Errorf("type %d is %q in the skill, %q in check", i, listed[i][1], m[1])
		}
	}
}

const (
	marketplace = "../.claude-plugin/marketplace.json"
	unreleased  = "0.0.0"
)

func pluginCommands(text string) []string {
	return regexp.MustCompile(`(?m)^\s*claude plugin .*$`).FindAllString(text, -1)
}

// The help and the README both tell how to add the plugin, so they must name
// the same commands, and the marketplace in them is the one this binary needs.
func TestPluginCommands_helpAndReadmeAgree(t *testing.T) {
	stdout, _, code := runWith("", "help")
	if code != 0 {
		t.Fatalf("help exit %d", code)
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		fmt.Sprintf("claude plugin marketplace add sviatsviatsviat/opinionated@marketplace/v%d --scope=project", requiredMarketplace),
		"claude plugin install conventional-commits@opinionated --scope=project",
	}
	for name, text := range map[string]string{"help": stdout, "README": string(readme)} {
		var got []string
		for _, line := range pluginCommands(text) {
			got = append(got, strings.TrimSpace(line))
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s has the plugin commands %q, want %q", name, got, want)
		}
	}
}

func ownVersion(t *testing.T) string {
	t.Helper()
	var manifest struct{ Version string }
	if err := json.Unmarshal(pluginManifest, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest.Version
}

func marketplaceProblems(source, pluginVersion string) []string {
	// Until the release the plugin is at 0.0.0 and the marketplace lists no
	// conventional-commits, as it must not name a tag that does not exist.
	var parsed struct {
		Metadata struct{ Version string }
		Plugins  []struct {
			Name   string
			Source struct{ Source, Path, Ref string }
		}
	}
	if err := json.Unmarshal([]byte(source), &parsed); err != nil {
		return []string{err.Error()}
	}
	for _, plugin := range parsed.Plugins {
		if plugin.Name != "conventional-commits" {
			continue
		}
		var problems []string
		if version, err := strconv.Atoi(parsed.Metadata.Version); err != nil || version < requiredMarketplace {
			problems = append(problems, fmt.Sprintf("metadata.version = %q, want a whole number of at least %d, the version this binary requires", parsed.Metadata.Version, requiredMarketplace))
		}
		if want := "conventional-commits/v" + pluginVersion; plugin.Source.Source != "git-subdir" || plugin.Source.Path != "conventional-commits/plugin" || plugin.Source.Ref != want {
			problems = append(problems, fmt.Sprintf("source of conventional-commits = %+v, want git-subdir of conventional-commits/plugin at %s", plugin.Source, want))
		}
		return problems
	}
	if pluginVersion != unreleased {
		return []string{fmt.Sprintf("the plugin is at %s, so the marketplace must list it at conventional-commits/v%[1]s", pluginVersion)}
	}
	return nil
}

func TestMarketplace_agreesWithThePlugin(t *testing.T) {
	source, err := os.ReadFile(marketplace)
	if err != nil {
		t.Fatal(err)
	}
	if problems := marketplaceProblems(string(source), ownVersion(t)); len(problems) > 0 {
		t.Error(strings.Join(problems, "\n"))
	}
}

func TestMarketplaceProblems(t *testing.T) {
	const released = "0.1.0"
	file := func(version string, plugins ...string) string {
		return fmt.Sprintf(`{"metadata": {"version": %q}, "plugins": [%s]}`, version, strings.Join(plugins, ","))
	}
	entry := func(ref string) string {
		return fmt.Sprintf(`{"name": "conventional-commits", "source": {"source": "git-subdir", "path": "conventional-commits/plugin", "ref": %q}}`, ref)
	}
	other := `{"name": "changelog"}`
	for _, tt := range []struct {
		name, marketplace, pluginVersion string
		want                             int
	}{
		{name: "before the release", marketplace: file("1", other), pluginVersion: unreleased},
		{name: "after the release", marketplace: file(strconv.Itoa(requiredMarketplace), other, entry("conventional-commits/v0.1.0")), pluginVersion: released},
		{name: "a newer marketplace", marketplace: file(strconv.Itoa(requiredMarketplace+1), other, entry("conventional-commits/v0.1.0")), pluginVersion: released},
		{name: "released with an older marketplace", marketplace: file(strconv.Itoa(requiredMarketplace-1), other, entry("conventional-commits/v0.1.0")), pluginVersion: released, want: 1},
		{name: "an entry at another tag", marketplace: file(strconv.Itoa(requiredMarketplace), entry("conventional-commits/v0.0.9")), pluginVersion: released, want: 1},
		{name: "a released plugin without an entry", marketplace: file(strconv.Itoa(requiredMarketplace), other), pluginVersion: released, want: 1},
		{name: "not JSON", marketplace: "{", pluginVersion: unreleased, want: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := marketplaceProblems(tt.marketplace, tt.pluginVersion); len(got) != tt.want {
				t.Errorf("problems = %q, want %d", got, tt.want)
			}
		})
	}
}
