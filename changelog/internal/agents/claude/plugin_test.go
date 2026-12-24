package claude

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const fakeClaude = "CHANGELOG_TEST_FAKE_CLAUDE"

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
