package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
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
	return runAt(t, dir, args...)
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

const (
	newCmd         = "new"
	listCmd        = "list"
	showCmd        = "show"
	firstFile      = "docs/decisions/0001-store-sessions.md"
	secondFile     = "docs/decisions/0002-move-sessions.md"
	outcomeStart   = "## Decision Outcome\n\nChosen option: \"Files\", because nothing has to run.\n"
	titleLine      = "# Store sessions in files\n\n"
	supersedesLine = "\nSupersedes ADR-0001\n"
)

var placeholders = regexp.MustCompile(`\{(?:[^{}]|\{[^{}]*\})*\}`)

func fill(text string) string {
	text = regexp.MustCompile(`(?m)^\* … .*\n`).ReplaceAllString(text, "")
	text = regexp.MustCompile(`\{title of option (\d)\}`).ReplaceAllString(text, "Option $1")
	return placeholders.ReplaceAllString(text, "text")
}

func readFile(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestNew(t *testing.T) {
	tests := []struct {
		name       string
		files      map[string]string
		args       []string
		wantOut    string
		wantErr    string
		wantStatus int
		wantFile   string
	}{
		{name: "the first record in a missing directory", args: []string{newCmd, "Store sessions"}, wantOut: firstFile + "\n", wantFile: firstFile},
		{name: "after the highest number", files: map[string]string{firstFile: record, "docs/decisions/0004-x.md": record}, args: []string{newCmd, "Move: sessions!"},
			wantOut: "docs/decisions/0005-move-sessions.md\n", wantFile: "docs/decisions/0005-move-sessions.md"},
		{name: "another directory", args: []string{"--dir=adr", newCmd, "A"}, wantOut: "adr/0001-a.md\n", wantFile: "adr/0001-a.md"},
		{name: "nothing usable for a file name", args: []string{newCmd, "日本語"}, wantStatus: 1,
			wantErr: "adr: error: the title \"日本語\" has no letter a-z or digit to name the file by\n"},
		{name: "a record to supersede that does not exist", files: map[string]string{firstFile: record}, args: []string{newCmd, "B", "--supersedes=2"}, wantStatus: 1,
			wantErr: "adr: error: cannot supersede ADR-0002: no record is numbered 0002\n"},
		{name: "a number that is none", args: []string{newCmd, "B", "--supersedes=two"}, wantStatus: 1,
			wantErr: "adr: error: \"two\" is not the number of a record: write it as 2, 0002 or ADR-0002\n"},
		{name: "no title", args: []string{newCmd}, wantStatus: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			populate(t, dir, tt.files)
			stdout, stderr, code := runAt(t, dir, tt.args...)
			if stdout != tt.wantOut || code != tt.wantStatus || (tt.wantErr != "" && stderr != tt.wantErr) || (tt.wantStatus == 1 && !strings.HasPrefix(stderr, "adr: error: ")) {
				t.Fatalf("stdout = %q, stderr = %q, exit %d; want %q, %q, %d", stdout, stderr, code, tt.wantOut, tt.wantErr, tt.wantStatus)
			}
			if tt.wantFile != "" && !strings.HasPrefix(readFile(t, dir, tt.wantFile), "# ") {
				t.Fatalf("%s was not written as a record", tt.wantFile)
			}
		})
	}
}

func TestNew_doesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "docs/decisions/0001-a.md"), 0o750); err != nil {
		t.Fatal(err)
	}
	if stdout, stderr, code := runAt(t, dir, newCmd, "A"); code != 1 || stdout != "" || !strings.Contains(stderr, "adr: error: ") {
		t.Fatalf("stdout = %q, stderr = %q, exit %d; want an error and nothing printed", stdout, stderr, code)
	}
}

func runAt(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code = run(args, environment{stdout: &out, stderr: &errOut})
	return filepath.ToSlash(out.String()), errOut.String(), code
}

func TestTemplateFilledInPassesCheck(t *testing.T) {
	dir := t.TempDir()
	if _, _, code := runAt(t, dir, newCmd, "Store sessions"); code != 0 {
		t.Fatalf("new exited %d", code)
	}
	if stdout, _, code := runAt(t, dir, checkCmd); code != 1 || stdout == "" {
		t.Fatalf("an unfilled template passed check: %q, exit %d", stdout, code)
	}
	if err := os.WriteFile(filepath.Join(dir, firstFile), []byte(fill(readFile(t, dir, firstFile))), 0o600); err != nil {
		t.Fatal(err)
	}
	if stdout, stderr, code := runAt(t, dir, checkCmd); code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("the filled template: stdout = %q, stderr = %q, exit %d; want check to pass", stdout, stderr, code)
	}
}

func TestNewCheckListShow(t *testing.T) {
	dir := t.TempDir()
	step := func(args ...string) string {
		t.Helper()
		stdout, stderr, code := runAt(t, dir, args...)
		if code != 0 || stderr != "" {
			t.Fatalf("%v: stdout = %q, stderr = %q, exit %d", args, stdout, stderr, code)
		}
		return stdout
	}
	finish := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(fill(readFile(t, dir, name))), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{newCmd, "Store sessions"}, {newCmd, "Move sessions", "--supersedes=ADR-0001"}, {newCmd, "Move them again", "--supersedes=1"}} {
		step(args...)
	}
	for _, name := range []string{"0001-store-sessions.md", "0002-move-sessions.md", "0003-move-them-again.md"} {
		finish("docs/decisions/" + name)
	}
	if out := step(checkCmd); out != "" {
		t.Fatalf("check printed %q", out)
	}
	wantList := `0001	Store sessions	docs/decisions/0001-store-sessions.md	superseded by 0002, 0003
0002	Move sessions	docs/decisions/0002-move-sessions.md
0003	Move them again	docs/decisions/0003-move-them-again.md
`
	if out := step(listCmd); out != wantList {
		t.Fatalf("list printed %q, want %q", out, wantList)
	}
	short := step(showCmd, "ADR-0001")
	if !strings.HasPrefix(short, "# Store sessions\n\nsuperseded by 0002, 0003\n\n## Decision Outcome\n\nChosen option: \"Option 1\", because text.") || !strings.Contains(short, "### Consequences") || strings.Contains(short, "Considered Options") {
		t.Fatalf("show printed %q", short)
	}
	if out := step(showCmd, "2", "--section=consequences"); !strings.HasPrefix(out, "### Consequences\n\n* Good, because text") || strings.Contains(out, "superseded") {
		t.Fatalf("show --section=consequences printed %q", out)
	}
	if out := step(showCmd, "0001", "--section=options,context"); !strings.HasPrefix(out, "superseded by 0002, 0003\n\n## Considered Options\n\n* Option 1\n* Option 2\n\n## Context") {
		t.Fatalf("show --section=options,context printed %q", out)
	}
	if out := step(showCmd, "0003", "--full"); out != readFile(t, dir, "docs/decisions/0003-move-them-again.md") {
		t.Fatalf("show --full printed %q", out)
	}
}

func TestList(t *testing.T) {
	brokenRecord := strings.Replace(record, "## Considered Options", "## Considered options", 1)
	files := map[string]string{
		firstFile:                   record,
		secondFile:                  strings.Replace(brokenRecord, "\n## Context", supersedesLine+"\n## Context", 1),
		"docs/decisions/0002-b.md":  record,
		"docs/decisions/notes.txt":  "x",
		"docs/decisions/0005-no.md": "no title\n",
	}
	stdout, stderr, code := runIn(t, files, listCmd)
	want := []string{
		"0001\tStore sessions in files\tdocs/decisions/0001-store-sessions.md\tsuperseded by 0002",
		"0002\tStore sessions in files\tdocs/decisions/0002-b.md",
		"0002\tStore sessions in files\tdocs/decisions/0002-move-sessions.md",
		"0005\t\tdocs/decisions/0005-no.md",
	}
	if got := strings.Split(strings.TrimSuffix(filepath.ToSlash(stdout), "\n"), "\n"); !slices.Equal(got, want) || stderr != "" || code != 0 {
		t.Fatalf("list printed %q, stderr %q, exit %d; want %q", got, stderr, code, want)
	}
	if stdout, stderr, code = runIn(t, nil, listCmd); stdout != "" || stderr != "" || code != 0 {
		t.Fatalf("list of no records printed %q, %q, exit %d", stdout, stderr, code)
	}
}

func TestShow(t *testing.T) {
	duplicate := map[string]string{firstFile: record, "docs/decisions/0001-other.md": record}
	tests := []struct {
		name       string
		files      map[string]string
		args       []string
		wantOut    string
		wantErr    string
		wantStatus int
	}{
		{name: "short form, the number as 1", files: map[string]string{firstFile: record}, args: []string{showCmd, "1"},
			wantOut: titleLine + outcomeStart},
		{name: "no consequences to show", files: map[string]string{firstFile: record}, args: []string{showCmd, "1", "--section=consequences"}, wantStatus: 1,
			wantErr: "adr: error: 0001-store-sessions.md has no consequences section\n"},
		{name: "an unknown section", files: map[string]string{firstFile: record}, args: []string{showCmd, "1", "--section=pros"}, wantStatus: 1,
			wantErr: "adr: error: unknown section \"pros\": use context, options, outcome, consequences or arguments\n"},
		{name: "an empty section", files: map[string]string{firstFile: record}, args: []string{showCmd, "1", "--section="}, wantStatus: 1,
			wantErr: "adr: error: unknown section \"\": use context, options, outcome, consequences or arguments\n"},
		{name: "an empty name in the list", files: map[string]string{firstFile: record}, args: []string{showCmd, "1", "--section=context,,outcome"}, wantStatus: 1,
			wantErr: "adr: error: unknown section \"\": use context, options, outcome, consequences or arguments\n"},
		{name: "section and full", files: map[string]string{firstFile: record}, args: []string{showCmd, "1", "--section=context", "--full"}, wantStatus: 1,
			wantErr: "adr: error: --section and --full can't be used together\n"},
		{name: "no such record", files: map[string]string{firstFile: record}, args: []string{showCmd, "2"}, wantStatus: 1, wantErr: "adr: error: no record is numbered 0002\n"},
		{name: "no records at all", args: []string{showCmd, "1"}, wantStatus: 1, wantErr: "adr: error: no record is numbered 0001\n"},
		{name: "two files with the number", files: duplicate, args: []string{showCmd, "ADR-0001"}, wantStatus: 1,
			wantErr: "adr: error: number 0001 is used by 0001-other.md and 0001-store-sessions.md\n"},
		{name: "not a number", args: []string{showCmd, "first"}, wantStatus: 1,
			wantErr: "adr: error: \"first\" is not the number of a record: write it as 2, 0002 or ADR-0002\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectRun(t, tt.files, tt.args, tt.wantOut, tt.wantErr, tt.wantStatus)
		})
	}
}

func expectRun(t *testing.T, files map[string]string, args []string, wantOut, wantErr string, wantStatus int) {
	t.Helper()
	stdout, stderr, code := runIn(t, files, args...)
	if stdout != wantOut || stderr != wantErr || code != wantStatus {
		t.Fatalf("stdout = %q, stderr = %q, exit %d; want %q, %q, %d", stdout, stderr, code, wantOut, wantErr, wantStatus)
	}
}

func TestCRLFRecords(t *testing.T) {
	crlf := strings.ReplaceAll(record, "\n", "\r\n")
	files := map[string]string{firstFile: crlf, secondFile: strings.Replace(crlf, "\r\n## Context", "\r\nSupersedes ADR-0001\r\n\r\n## Context", 1)}
	dir := t.TempDir()
	populate(t, dir, files)
	if stdout, stderr, code := runAt(t, dir, checkCmd); stdout != "" || stderr != "" || code != 0 {
		t.Fatalf("check printed %q, %q, exit %d", stdout, stderr, code)
	}
	wantList := "0001\tStore sessions in files\tdocs/decisions/0001-store-sessions.md\tsuperseded by 0002\n"
	if stdout, _, _ := runAt(t, dir, listCmd); !strings.HasPrefix(stdout, wantList) {
		t.Fatalf("list printed %q, want it to start with %q", stdout, wantList)
	}
	if stdout, _, code := runAt(t, dir, showCmd, "1"); code != 0 || !strings.HasPrefix(stdout, "# Store sessions in files\r\n\r\nsuperseded by 0002\r\n\r\n## Decision Outcome") {
		t.Fatalf("show printed %q, exit %d", stdout, code)
	}
	if stdout, _, _ := runAt(t, dir, showCmd, "1", "--full"); !strings.HasPrefix(stdout, "# Store sessions in files\r\n\r\nsuperseded by 0002\r\n\r\n## Context") {
		t.Fatalf("show --full printed %q", stdout)
	}
}
