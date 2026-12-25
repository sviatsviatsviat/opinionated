package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	checkCmd   = "check"
	gitCmd     = "git"
	mainBranch = "main"
	storeFile  = "docs/decisions/0001-store.md"
	missingOpt = ":1: missing \"## Considered Options\""
	chosenOpt  = ":12: chosen option \"Files\" is not one of the considered options"
)

const record = `# Store sessions in files

## Context and Problem Statement

Where do sessions live?

## Considered Options

- Files
- A database

## Decision Outcome

Chosen option: "Files", because nothing has to run.

## Pros and Cons of the Options

### Files

- Good, because nothing has to run
- Bad, because they cannot be queried

### A database

- Good, because it can be queried
- Bad, because it has to run
`

func runIn(t *testing.T, files map[string]string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	dir := t.TempDir()
	populate(t, dir, files)
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code = run(args, environment{stdout: &out, stderr: &errOut})
	return out.String(), errOut.String(), code
}

func TestCheck(t *testing.T) {
	broken := strings.Replace(record, "## Considered Options", "## Considered options", 1)
	tests := []struct {
		name          string
		files         map[string]string
		args          []string
		wantOut       []string
		wantErr       string
		wantErrPrefix string
		wantStatus    int
	}{
		{name: "no directory", args: []string{checkCmd}},
		{name: "valid records", files: map[string]string{storeFile: record}, args: []string{checkCmd}},
		{name: "a record with problems", files: map[string]string{storeFile: broken}, args: []string{checkCmd}, wantStatus: 1,
			wantOut: []string{storeFile + missingOpt, storeFile + chosenOpt}},
		{name: "a gap and a stray file", files: map[string]string{"docs/decisions/0002-store.md": record, "docs/decisions/notes.txt": "x"}, args: []string{checkCmd}, wantStatus: 1,
			wantOut: []string{"docs/decisions: number 0001 is missing", "docs/decisions/notes.txt: must be a file named NNNN-title-with-dashes.md"}},
		{name: "another directory", files: map[string]string{"adr/0001-store.md": broken, storeFile: broken}, args: []string{"--dir=adr", checkCmd}, wantStatus: 1,
			wantOut: []string{"adr/0001-store.md" + missingOpt, "adr/0001-store.md" + chosenOpt}},
		{name: "the directory is a file", files: map[string]string{"docs/decisions": "x"}, args: []string{checkCmd},
			wantErrPrefix: "adr: error: ", wantStatus: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runIn(t, tt.files, tt.args...)
			var wantBuilder strings.Builder
			for _, line := range tt.wantOut {
				fmt.Fprintln(&wantBuilder, line)
			}
			want := wantBuilder.String()
			if filepath.ToSlash(stdout) != want || stderrDiffers(stderr, tt.wantErr, tt.wantErrPrefix) || code != tt.wantStatus {
				t.Fatalf("stdout = %q, stderr = %q, exit %d; want %q, %q, %d", stdout, stderr, code, want, tt.wantErr, tt.wantStatus)
			}
		})
	}
}

func stderrDiffers(stderr, want, prefix string) bool {
	if prefix == "" {
		return stderr != want
	}
	return !strings.HasPrefix(stderr, prefix) || !strings.Contains(filepath.ToSlash(stderr), "docs/decisions")
}

func TestVersionAndHelp(t *testing.T) {
	stdout, _, code := runIn(t, nil, "version")
	if code != 0 || !strings.HasPrefix(stdout, "v") {
		t.Fatalf("version printed %q, exit %d", stdout, code)
	}
	stdout, _, code = runIn(t, nil, "help", checkCmd)
	if code != 0 || !strings.Contains(stdout, "Usage: adr check") {
		t.Fatalf("help check printed %q, exit %d", stdout, code)
	}
	stdout, _, code = runIn(t, nil, "help")
	if code != 0 || !strings.Contains(stdout, "Usage: adr <command>") {
		t.Fatalf("help printed %q, exit %d", stdout, code)
	}
}

func TestUsageError(t *testing.T) {
	_, stderr, code := runIn(t, nil, "frobnicate")
	if code != 1 || !strings.HasPrefix(stderr, "adr: error: ") {
		t.Fatalf("stderr = %q, exit %d, want an adr: error: and exit 1", stderr, code)
	}
}

func TestCheckGit(t *testing.T) {
	const (
		changedWarning = "adr: warning: docs/decisions/0001-store.md: the branch changed an accepted decision record, which may alter a decision without a new one\n"
		deletedWarning = "adr: warning: docs/decisions/0001-store.md: the branch deleted an accepted decision record, which may drop a decision that still holds\n"
	)
	tests := []struct {
		name       string
		edit       func(t *testing.T, root string)
		args       []string
		inDir      string
		wantOut    string
		wantErr    string
		wantStatus int
		prefixOnly bool
	}{
		{name: "an unchanged record", args: []string{checkCmd, gitCmd, mainBranch}},
		{name: "a changed record", edit: func(t *testing.T, root string) {
			populate(t, root, map[string]string{storeFile: record + "\nMore.\n"})
		}, args: []string{checkCmd, gitCmd, mainBranch}, wantErr: changedWarning},
		{name: "a deleted directory", edit: func(t *testing.T, root string) {
			if err := os.RemoveAll(filepath.Join(root, "docs")); err != nil {
				t.Fatal(err)
			}
		}, args: []string{checkCmd, gitCmd, mainBranch}, wantErr: deletedWarning},
		{name: "a warning and a problem", edit: func(t *testing.T, root string) {
			populate(t, root, map[string]string{storeFile: strings.Replace(record, "## Considered Options", "## Considered options", 1)})
		}, args: []string{checkCmd, gitCmd, mainBranch}, wantStatus: 1,
			wantOut: storeFile + missingOpt + "\n" + storeFile + chosenOpt + "\n", wantErr: changedWarning},
		{name: "a subdirectory", edit: func(t *testing.T, root string) {
			populate(t, root, map[string]string{storeFile: record + "\nMore.\n"})
		}, inDir: "src", args: []string{"--dir=../docs/decisions", checkCmd, gitCmd, mainBranch},
			wantErr: "adr: warning: ../docs/decisions/0001-store.md: the branch changed an accepted decision record, which may alter a decision without a new one\n"},
		{name: "an unknown base", args: []string{checkCmd, gitCmd, "nowhere"}, wantStatus: 1, wantErr: "adr: error: fatal: bad revision 'nowhere'", prefixOnly: true},
		{name: "a base that looks like an option", args: []string{checkCmd, gitCmd, "--", "-x"}, wantStatus: 1, wantErr: "adr: error: fatal: bad revision '-x'", prefixOnly: true},
		{name: "no base", args: []string{checkCmd, gitCmd}, wantStatus: 1, wantErr: "adr: error: git needs a base to compare with, as in: adr check git origin/main\n"},
		{name: "a base without git", args: []string{checkCmd, mainBranch}, wantStatus: 1, wantErr: "adr: error: [<mode>] must be one of", prefixOnly: true},
		{name: "no format command", args: []string{checkCmd, "format"}, wantStatus: 1, wantErr: "adr: error: [<mode>] must be one of", prefixOnly: true},
		{name: "a base too many", args: []string{checkCmd, gitCmd, mainBranch, mainBranch}, wantStatus: 1, wantErr: "adr: error: unexpected argument", prefixOnly: true},
		{name: "a base with no mode", args: []string{checkCmd, "", mainBranch}, wantStatus: 1, wantErr: "adr: error: a base is for git only, as in: adr check git origin/main\n"},
		{name: "check needs no git", edit: func(t *testing.T, root string) {
			t.Setenv("PATH", "")
			populate(t, root, map[string]string{storeFile: record + "\nMore.\n"})
		}, args: []string{checkCmd}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRepository(t)
			if tt.edit != nil {
				tt.edit(t, root)
			}
			t.Chdir(filepath.Join(root, tt.inDir))
			var out, errOut bytes.Buffer
			code := run(tt.args, environment{stdout: &out, stderr: &errOut})
			if filepath.ToSlash(out.String()) != tt.wantOut || !stderrIs(filepath.ToSlash(errOut.String()), tt.wantErr, tt.prefixOnly) || code != tt.wantStatus {
				t.Fatalf("stdout = %q, stderr = %q, exit %d; want %q, %q, %d", out.String(), errOut.String(), code, tt.wantOut, tt.wantErr, tt.wantStatus)
			}
		})
	}
}

func newRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"GIT_AUTHOR", "GIT_COMMITTER"} {
		t.Setenv(name+"_NAME", "n")
		t.Setenv(name+"_EMAIL", "n@example.com")
	}
	t.Setenv("LC_ALL", "C")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	populate(t, root, map[string]string{storeFile: record, "src/app.go": "package app\n"})
	for _, args := range [][]string{{"init", "-q", "-b", mainBranch}, {"add", "-A"}, {"commit", "-q", "-m", "initial"}, {"checkout", "-q", "-b", "feature"}} {
		command := exec.Command("git", args...)
		command.Dir = root
		if out, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return root
}

func TestCheckGitOutsideRepository(t *testing.T) {
	_, stderr, code := runIn(t, map[string]string{storeFile: record}, checkCmd, gitCmd, "main")
	if code != 1 || !strings.HasPrefix(stderr, "adr: error: fatal: not a git repository") {
		t.Fatalf("stderr = %q, exit %d", stderr, code)
	}
}

func populate(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func stderrIs(got, want string, prefixOnly bool) bool {
	if prefixOnly {
		return strings.HasPrefix(got, want)
	}
	return got == want
}
