package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/alecthomas/kong"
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
	tests := []runCase{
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
	expectRuns(t, tests)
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

const (
	searchCmd    = "search"
	sessionsFile = "docs/decisions/0001-sessions.md"
	restartLine  = "0001 consequences: Store sessions in files\n"
)

func searchRecord(title, context, outcome, consequences string) string {
	r := strings.NewReplacer(
		"# Store sessions in files", "# "+title,
		"Where do sessions live?", context,
		"nothing has to run.\n", fmt.Sprintf("%s.\n\n### Consequences\n\n%s\n", outcome, consequences),
	)
	return r.Replace(record)
}

var searchFiles = map[string]string{
	sessionsFile:                   searchRecord("Store sessions in files", "Where do sessions live?", "nothing has to run", "Sessions survive a restart."),
	"docs/decisions/0002-lint.md":  searchRecord("Report exemptions as warnings", "Exemptions hide problems.", "they stay visible", "Every exemption is reported as a warning of a check."),
	"docs/decisions/0003-cache.md": searchRecord("Cache results", "Builds are slow.", "it is fast", "Stale results are possible."),
}

func TestSearch(t *testing.T) {
	tests := []runCase{
		{name: "word endings, the section that has the words first", files: searchFiles, args: []string{searchCmd, "exempting", "warnings"},
			wantOut: "0002 consequences: Report exemptions as warnings\n0002 outcome: Report exemptions as warnings\n0002 context: Report exemptions as warnings\n"},
		{name: "a typo", files: searchFiles, args: []string{searchCmd, "restrat"},
			wantOut: restartLine},
		{name: "a word only in a title leads to the outcome", files: searchFiles, args: []string{searchCmd, "cache"},
			wantOut: "0003 outcome: Cache results\n"},
		{name: "a limit", files: searchFiles, args: []string{searchCmd, "exemptions", "--limit=2"},
			wantOut: "0002 context: Report exemptions as warnings\n0002 consequences: Report exemptions as warnings\n"},
		{name: "limit zero", files: searchFiles, args: []string{searchCmd, "queried", "--limit=0"}, wantStatus: 1,
			wantErr: "adr: error: --limit must be at least 1\n"},
		{name: "no match", files: searchFiles, args: []string{searchCmd, "zebra"}},
		{name: "no records", args: []string{searchCmd, "sessions"}},
		{name: "an empty query", files: searchFiles, args: []string{searchCmd, "the"}, wantStatus: 1,
			wantErr: "adr: error: the query has no searchable words\n"},
		{name: "a directory of records of another name", files: map[string]string{"records/0001-x.md": searchFiles[sessionsFile]}, args: []string{"--dir=records", searchCmd, "restart"},
			wantOut: restartLine},
	}
	expectRuns(t, tests)
}

type runCase struct {
	name       string
	files      map[string]string
	args       []string
	wantOut    string
	wantErr    string
	wantStatus int
}

func expectRuns(t *testing.T, tests []runCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectRun(t, tt.files, tt.args, tt.wantOut, tt.wantErr, tt.wantStatus)
		})
	}
}

func TestSearch_severalSectionsMatch(t *testing.T) {
	stdout, _, _ := runIn(t, searchFiles, searchCmd, "queried", "--limit=100")
	got := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	slices.Sort(got)
	want := []string{"0001 arguments: Store sessions in files", "0002 arguments: Report exemptions as warnings", "0003 arguments: Cache results"}
	if !slices.Equal(got, want) {
		t.Fatalf("printed %q, want the arguments of each record %q", got, want)
	}
}

func TestSearch_skipsAndReadsWhatCanBeRead(t *testing.T) {
	files := map[string]string{
		sessionsFile:                      searchRecord("Store sessions in files", "Where do sessions live?", "nothing has to run", "Sessions survive."),
		"docs/decisions/notes.md":         searchRecord("Sessions notes", "Sessions here.", "sessions", "Sessions."),
		"docs/decisions/0004-nameless.md": "no title, but sessions\n",
		"docs/decisions/0005-broken.md":   strings.Replace(searchRecord("Broken sessions", "A.", "b", "c"), "## Considered Options", "## Considered options", 1),
		"docs/decisions/0006-sess.md":     "# Sessions only in the title\n",
	}
	stdout, stderr, code := runIn(t, files, searchCmd, "sessions", "--limit=100")
	got := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	for _, line := range got {
		if strings.Contains(line, "notes") || strings.HasPrefix(line, "0004") || strings.HasPrefix(line, "0006") {
			t.Errorf("a record without a section or a stray file is listed: %q", line)
		}
	}
	for _, want := range []string{"0001 context: Store sessions in files", "0005 outcome: Broken sessions"} {
		if !slices.Contains(got, want) {
			t.Errorf("%q is missing from %q", want, got)
		}
	}
	if slices.ContainsFunc(got, func(l string) bool { return strings.HasPrefix(l, "0005 options") }) {
		t.Errorf("the missing section is listed: %q", got)
	}
	if stderr != "" || code != 0 {
		t.Fatalf("stderr %q, exit %d", stderr, code)
	}
}

func TestSearch_everyLineLeadsToShow(t *testing.T) {
	dir := t.TempDir()
	populate(t, dir, searchFiles)
	dir = filepath.Join(dir, "docs/decisions")
	stdout, _, code := runAt(t, dir, "--dir=.", searchCmd, "results exemptions sessions queried restart", "--limit=100")
	if code != 0 || stdout == "" {
		t.Fatalf("search printed %q, exit %d", stdout, code)
	}
	for _, line := range strings.Split(strings.TrimSuffix(stdout, "\n"), "\n") {
		head, _, _ := strings.Cut(line, ":")
		number, section, _ := strings.Cut(head, " ")
		shown, stderr, code := runAt(t, dir, "--dir=.", "show", number, "--section="+section)
		if code != 0 || stderr != "" || shown == "" {
			t.Errorf("%q does not lead to show: %q, %q, exit %d", line, shown, stderr, code)
		}
	}
}

func TestSearch_recordWithoutTitleOrOutcome(t *testing.T) {
	untitled := strings.Replace(searchRecord("x", "Zebras here.", "y", "z"), "# x\n", "", 1)
	noOutcome := "# Quokka habits\n\n## Context and Problem Statement\n\nWhere?\n\n## Considered Options\n\n- A\n- B\n"
	files := map[string]string{"docs/decisions/0004-nameless.md": untitled, "docs/decisions/0005-quokka.md": noOutcome}
	expectRuns(t, []runCase{
		{name: "no title is printed by the file name", files: files, args: []string{searchCmd, "zebras"}, wantOut: "0004 context: 0004-nameless.md\n"},
		{name: "the file name is not searched", files: files, args: []string{searchCmd, "nameless"}},
		{name: "a title with no outcome goes with the first section", files: files, args: []string{searchCmd, "quokka"}, wantOut: "0005 context: Quokka habits\n"},
	})
}

func TestSearch_crlfRecords(t *testing.T) {
	files := map[string]string{sessionsFile: strings.ReplaceAll(searchFiles[sessionsFile], "\n", "\r\n")}
	expectRuns(t, []runCase{
		{name: "a title ends at the line ending", files: files, args: []string{searchCmd, "restart"}, wantOut: restartLine},
		{name: "a title word", files: files, args: []string{searchCmd, "store"}, wantOut: "0001 outcome: Store sessions in files\n"},
	})
}

func TestSearch_twoFilesWithOneNumber(t *testing.T) {
	files := map[string]string{
		"docs/decisions/0001-a.md": searchRecord("Alpha", "Zebras.", "x", "y"),
		"docs/decisions/0001-b.md": searchRecord("Beta", "Zebras.", "x", "y"),
	}
	stdout, stderr, code := runIn(t, files, searchCmd, "zebras")
	if want := "0001 context: Alpha\n0001 context: Beta\n"; stdout != want || stderr != "" || code != 0 {
		t.Fatalf("stdout = %q, stderr = %q, exit %d; want %q", stdout, stderr, code, want)
	}
}

const (
	installCmd   = "install"
	claudeCmd    = "claude"
	doctorCmd    = "doctor"
	skillFile    = "plugin/skills/adr/SKILL.md"
	marketplace  = "../.claude-plugin/marketplace.json"
	unreleased   = "0.0.0"
	scopeProject = "--scope=project"
	noRecords    = "ok    docs/decisions has no records"
	okPath       = "ok    adr is on PATH (/bin/adr)"
)

func ownVersion(t *testing.T) string {
	t.Helper()
	var manifest struct{ Version string }
	if err := json.Unmarshal(pluginManifest, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest.Version
}

func runWith(t *testing.T, dir string, env environment, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	env.stdout, env.stderr = &out, &errOut
	code = run(args, env)
	return filepath.ToSlash(out.String()), errOut.String(), code
}

func TestInstallClaude(t *testing.T) {
	var calls []string
	env := environment{
		readSettings: func() ([]byte, error) { return nil, fs.ErrNotExist },
		claude: func(command *exec.Cmd) ([]byte, error) {
			calls = append(calls, strings.Join(command.Args, " "))
			return nil, nil
		},
	}
	stdout, stderr, code := runWith(t, t.TempDir(), env, installCmd, claudeCmd)
	want := []string{
		fmt.Sprintf("claude plugin marketplace add sviatsviatsviat/opinionated@marketplace/v%d %s", requiredMarketplace, scopeProject),
		"claude plugin install adr@opinionated " + scopeProject,
		"claude plugin update adr@opinionated " + scopeProject,
	}
	if code != 0 || stdout != "" || stderr != "" || !slices.Equal(calls, want) {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, ran %q, want exit 0, no output and %q", code, stdout, stderr, calls, want)
	}
}

func TestInstallClaude_failure(t *testing.T) {
	env := environment{
		readSettings: func() ([]byte, error) { return []byte("{"), nil },
		claude:       func(*exec.Cmd) ([]byte, error) { t.Error("claude ran"); return nil, nil },
	}
	if _, stderr, code := runWith(t, t.TempDir(), env, installCmd, claudeCmd); code != 1 || !strings.HasPrefix(stderr, "adr: error: .claude/settings.json: ") {
		t.Fatalf("exit = %d, stderr = %q, want exit 1 and the error of the settings", code, stderr)
	}
}

func TestInstallClaude_optionAsSource(t *testing.T) {
	env := environment{
		readSettings: func() ([]byte, error) {
			return []byte(`{"extraKnownMarketplaces": {"opinionated": {"source": {"source": "url", "url": "-o"}}}}`), nil
		},
		claude: func(*exec.Cmd) ([]byte, error) { t.Error("claude ran"); return nil, nil },
	}
	want := "adr: error: .claude/settings.json: the source of the opinionated marketplace starts with \"-\": \"-o\"\n"
	if _, stderr, code := runWith(t, t.TempDir(), env, installCmd, claudeCmd); code != 1 || stderr != want {
		t.Fatalf("exit = %d, stderr = %q, want exit 1 and %q", code, stderr, want)
	}
}

func okPlugin(detail string) string {
	return fmt.Sprintf("ok    the Claude Code plugin is installed (%s)", detail)
}

func TestDoctor(t *testing.T) {
	own := ownVersion(t)
	const (
		noPlugin = "FAIL  the Claude Code plugin is not installed for this directory; install it with: adr install claude"
		failed   = "FAIL  docs/decisions does not pass check; list the problems with the check command"
	)
	for _, tt := range []struct {
		name      string
		files     map[string]string
		args      []string
		plugins   string
		missing   bool
		wantCode  int
		wantLines []string
	}{
		{name: "all ok", files: map[string]string{storeFile: record}, wantLines: []string{"ok    docs/decisions passes check", okPath, okPlugin(own)}},
		{name: "records elsewhere", files: map[string]string{"records/0001-store.md": record}, args: []string{"--dir=records"}, wantLines: []string{"ok    records passes check", okPath, okPlugin(own)}},
		{name: "no records and a newer plugin", plugins: `[{"id": "adr@opinionated", "version": "99.0.0", "enabled": true}]`,
			wantLines: []string{noRecords, okPath, okPlugin(fmt.Sprintf("99.0.0, newer than adr %s, which can be updated", own))}},
		{name: "a record with problems", files: map[string]string{storeFile: "# x\n"}, wantCode: 1, wantLines: []string{failed, okPath, okPlugin(own)}},
		{name: "a gap in the numbers", files: map[string]string{"docs/decisions/0002-store.md": record}, wantCode: 1, wantLines: []string{failed, okPath, okPlugin(own)}},
		{name: "records that cannot be read", files: map[string]string{"docs/decisions": "x"}, wantCode: 1, wantLines: []string{"FAIL  docs/decisions cannot be read (", okPath, okPlugin(own)}},
		{name: "not on PATH", missing: true, wantCode: 1, wantLines: []string{noRecords,
			"FAIL  adr is not on PATH; install it as https://github.com/sviatsviatsviat/opinionated/blob/main/adr/README.md#install says", okPlugin(own)}},
		{name: "no plugin", plugins: "[]", wantCode: 1, wantLines: []string{noRecords, okPath, noPlugin}},
		{name: "an older plugin", plugins: `[{"id": "adr@opinionated", "version": "0.0.0-old", "enabled": true}]`, wantCode: 1,
			wantLines: []string{noRecords, okPath, fmt.Sprintf("FAIL  the Claude Code plugin is 0.0.0-old but adr is %s; use: adr install claude", own)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			populate(t, dir, tt.files)
			plugins := tt.plugins
			if plugins == "" {
				plugins = fmt.Sprintf(`[{"id": "adr@opinionated", "version": %q, "enabled": true}]`, own)
			}
			env := environment{
				lookPath: func(string) (string, error) {
					if tt.missing {
						return "", errors.New("not found")
					}
					return "/bin/adr", nil
				},
				claude: func(command *exec.Cmd) ([]byte, error) {
					if got := strings.Join(command.Args, " "); got != "claude plugin list --json" {
						t.Errorf("ran %s", got)
					}
					return []byte(plugins), nil
				},
			}
			stdout, stderr, code := runWith(t, dir, env, append(tt.args, doctorCmd)...)
			lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
			if code != tt.wantCode || stderr != "" || len(lines) != len(tt.wantLines) {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit %d and %d lines", code, stdout, stderr, tt.wantCode, len(tt.wantLines))
			}
			for i, want := range tt.wantLines {
				if !strings.HasPrefix(lines[i], want) {
					t.Errorf("line %d = %q, want it to start with %q", i, lines[i], want)
				}
			}
		})
	}
}

func TestHelp_installAndDoctor(t *testing.T) {
	for _, command := range [][]string{{installCmd}, {installCmd, claudeCmd}, {doctorCmd}} {
		t.Run(strings.Join(command, " "), func(t *testing.T) {
			dir := t.TempDir()
			want, _, _ := runWith(t, dir, environment{}, append(slices.Clone(command), "--help")...)
			stdout, stderr, code := runWith(t, dir, environment{}, append([]string{"help"}, command...)...)
			if code != 0 || want == "" || stdout != want || stderr != "" {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want stdout %q", code, stdout, stderr, want)
			}
		})
	}
}

func marketplaceProblems(source, pluginVersion string) []string {
	// Until the release the plugin is at 0.0.0 and the marketplace lists no adr,
	// as it must not name a tag that does not exist.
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
		if plugin.Name != "adr" {
			continue
		}
		var problems []string
		if version, err := strconv.Atoi(parsed.Metadata.Version); err != nil || version < requiredMarketplace {
			problems = append(problems, fmt.Sprintf("metadata.version = %q, want a whole number of at least %d, the version this binary requires", parsed.Metadata.Version, requiredMarketplace))
		}
		if want := "adr/v" + pluginVersion; plugin.Source.Source != "git-subdir" || plugin.Source.Path != "adr/plugin" || plugin.Source.Ref != want {
			problems = append(problems, fmt.Sprintf("source of adr = %+v, want git-subdir of adr/plugin at %s", plugin.Source, want))
		}
		return problems
	}
	if pluginVersion != unreleased {
		return []string{fmt.Sprintf("the plugin is at %s, so the marketplace must list it at adr/v%[1]s", pluginVersion)}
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
		return fmt.Sprintf(`{"name": "adr", "source": {"source": "git-subdir", "path": "adr/plugin", "ref": %q}}`, ref)
	}
	other := `{"name": "changelog"}`
	for _, tt := range []struct {
		name, marketplace, pluginVersion string
		want                             int
	}{
		{name: "before the release", marketplace: file("1", other), pluginVersion: unreleased},
		{name: "after the release", marketplace: file(strconv.Itoa(requiredMarketplace), other, entry("adr/v0.1.0")), pluginVersion: released},
		{name: "a newer marketplace", marketplace: file(strconv.Itoa(requiredMarketplace+1), other, entry("adr/v0.1.0")), pluginVersion: released},
		{name: "released with an older marketplace", marketplace: file(strconv.Itoa(requiredMarketplace-1), other, entry("adr/v0.1.0")), pluginVersion: released, want: 1},
		{name: "an entry at another tag", marketplace: file(strconv.Itoa(requiredMarketplace), entry("adr/v0.0.9")), pluginVersion: released, want: 1},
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

func TestSkill_namesEveryCommandButInstall(t *testing.T) {
	skill, err := os.ReadFile(skillFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range kong.Must(&app{}).Model.Children {
		if command.Name != installCmd && !strings.Contains(string(skill), "adr "+command.Name) {
			t.Errorf("the skill does not mention `adr %s`", command.Name)
		}
	}
}

func TestSkill_commandsParse(t *testing.T) {
	skill, err := os.ReadFile(skillFile)
	if err != nil {
		t.Fatal(err)
	}
	words := regexp.MustCompile(`"[^"]*"|\S+`)
	var commands []string
	for _, span := range regexp.MustCompile("(?m)^    (adr .*)$|`(adr [^`]*)`").FindAllStringSubmatch(string(skill), -1) {
		commands = append(commands, strings.TrimSpace(strings.SplitN(span[1]+span[2], " #", 2)[0]))
	}
	if len(commands) < 10 {
		t.Fatalf("found only the commands %q in the skill", commands)
	}
	for _, command := range commands {
		args := words.FindAllString(command, -1)[1:]
		for i, arg := range args {
			args[i] = strings.Trim(arg, `"`)
		}
		if _, err := kong.Must(&app{}).Parse(args); err != nil {
			t.Errorf("`%s` in the skill does not parse: %v", command, err)
		}
	}
}
