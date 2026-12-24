package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/alecthomas/kong"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/agents/claude"
)

const (
	fileFlag       = "--file"
	helpFlag       = "--help"
	openError      = "changelog: error: open CHANGELOG.md:"
	initCmdName    = "init"
	addCmdName     = "add"
	editCmdName    = "edit"
	removeCmdName  = "remove"
	releaseCmdName = "release"
	yankCmdName    = "yank"
	clean          = "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- c\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	help           = "Usage: changelog <command> [flags]"
	changelogFile  = "CHANGELOG.md"
	checkCmdName   = "check"
	showCmdName    = "show"
)

var runCases = []struct {
	name     string
	args     []string
	files    map[string]string
	wantCode int
	wantOut  string
	wantErr  string
	wantHelp string
}{
	{name: "check passes silently", args: []string{checkCmdName}, files: map[string]string{changelogFile: clean}},
	{name: "check with findings", args: []string{checkCmdName}, files: map[string]string{changelogFile: "## [1.0.0]\n"}, wantCode: 1,
		wantOut: "CHANGELOG.md:1: the first section must be \"## [Unreleased]\"\nCHANGELOG.md:1: \"## [1.0.0]\" must be \"## [X.Y.Z] - YYYY-MM-DD\"\n"},
	{name: "check a file by path", args: []string{fileFlag, "docs/log.md", "check"}, files: map[string]string{"docs/log.md": "## [Unreleased]\n### Added\n### Added\n"}, wantCode: 1,
		wantOut: "docs/log.md:3: \"### Added\" appears twice in the section\n"},
	{name: "check a missing file", args: []string{checkCmdName}, wantCode: 1, wantErr: openError},
	{name: "show Unreleased by default", args: []string{showCmdName}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n1. a\n2. b\n\n### Fixed\n\n1. c\n"},
	{name: "show raw", args: []string{showCmdName, "--raw"}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n- a\n- b\n\n### Fixed\n\n- c\n"},
	{name: "show a version", args: []string{showCmdName, "1.0.0"}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n1. d\n"},
	{name: "show an empty section", args: []string{showCmdName}, files: map[string]string{changelogFile: "## [Unreleased]\n\n## [1.0.0] - 2026-01-02\n"}},
	{name: "show an absent section", args: []string{showCmdName, "2.0.0"}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: CHANGELOG.md has no section \"2.0.0\"\n"},
	{name: "show a missing file", args: []string{showCmdName}, wantCode: 1, wantErr: openError},
	{name: "no command", wantCode: 1, wantErr: "changelog: error: expected one of"},
	{name: "unknown command", args: []string{"nosuch"}, wantCode: 1, wantErr: "changelog: error: unexpected argument nosuch"},
	{name: "unknown flag", args: []string{checkCmdName, "--nosuch"}, wantCode: 1, wantErr: "changelog: error: unknown flag --nosuch"},
	{name: "help", args: []string{helpFlag}, wantHelp: help},
	{name: "command help", args: []string{showCmdName, helpFlag}, wantHelp: "Usage: changelog show [<version>] [flags]"},
}

func testEnv(stdin io.Reader, stdout, stderr io.Writer, now func() time.Time) environment {
	return environment{stdin: stdin, stdout: stdout, stderr: stderr, now: now, lookPath: func(string) (string, error) { return "/bin/changelog", nil }}
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRun(t *testing.T) {
	for _, tt := range runCases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, tt.files)
			t.Chdir(dir)
			var stdout, stderr bytes.Buffer
			code := run(tt.args, testEnv(strings.NewReader(""), &stdout, &stderr, time.Now))
			if code != tt.wantCode {
				t.Errorf("exit = %d, want %d", code, tt.wantCode)
			}
			if tt.wantHelp != "" {
				if !strings.HasPrefix(stdout.String(), tt.wantHelp) {
					t.Errorf("stdout = %q, want it to start with %q", &stdout, tt.wantHelp)
				}
			} else if stdout.String() != tt.wantOut {
				t.Errorf("stdout = %q, want %q", &stdout, tt.wantOut)
			}
			if !strings.HasPrefix(stderr.String(), tt.wantErr) || (tt.wantErr == "" && stderr.Len() != 0) {
				t.Errorf("stderr = %q, want %q", &stderr, tt.wantErr)
			}
		})
	}
}

const (
	base      = "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	initFile  = "# Changelog\n\nAll notable changes to this project are documented here.\n\nThe format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).\n\n## [Unreleased]\n"
	addedKind = "added"
	fixedKind = "fixed"
)

var writeCases = []struct {
	name     string
	args     []string
	stdin    string
	file     string
	wantFile string
	empty    bool
	wantCode int
	wantErr  string
}{
	{name: addCmdName, args: []string{addCmdName, addedKind, "c"}, file: base, wantFile: strings.Replace(base, "- b\n", "- b\n- c\n", 1)},
	{name: "add from stdin", args: []string{addCmdName, fixedKind, "-"}, stdin: "uses `x`\n", file: base, wantFile: strings.Replace(base, "\n## [v1.0.0]", "\n### Fixed\n\n- uses `x`\n\n## [v1.0.0]", 1)},
	{name: "add to a missing --file", args: []string{fileFlag, otherLog, addCmdName, addedKind, "c"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: open log.md:"},
	{name: editCmdName, args: []string{editCmdName, addedKind, "2", "B"}, file: base, wantFile: strings.Replace(base, "- b", "- B", 1)},
	{name: "edit from stdin", args: []string{editCmdName, addedKind, "1", "-"}, stdin: " A \n", file: base, wantFile: strings.Replace(base, "- a", "- A", 1)},
	{name: removeCmdName, args: []string{removeCmdName, addedKind, "1"}, file: base, wantFile: strings.Replace(base, "- a\n", "", 1)},
	{name: releaseCmdName, args: []string{releaseCmdName, "v1.1.0"}, file: base, wantFile: strings.Replace(base, "## [Unreleased]\n", "## [Unreleased]\n\n## [v1.1.0] - 2026-12-24\n", 1)},
	{name: yankCmdName, args: []string{yankCmdName, "1.0.0"}, file: base, wantFile: strings.Replace(base, "2026-01-02", "2026-01-02 [YANKED]", 1)},
	{name: "yank a missing release", args: []string{yankCmdName, "2.0.0"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: there is no release \"2.0.0\""},
	{name: initCmdName, args: []string{initCmdName}, wantFile: initFile},
	{name: "init on an existing file", args: []string{initCmdName}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: CHANGELOG.md already exists"},
	{name: "init on an existing empty file", args: []string{initCmdName}, empty: true, wantCode: 1, wantErr: "changelog: error: CHANGELOG.md already exists"},
	{name: "init in a missing directory", args: []string{fileFlag, "missing/CHANGELOG.md", initCmdName}, wantCode: 1, wantErr: "changelog: error: open missing/CHANGELOG.md:"},
	{name: "add with a bad kind", args: []string{addCmdName, "improved", "c"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: <kind> must be one of"},
	{name: "add with a bad entry", args: []string{addCmdName, addedKind, "-"}, stdin: "- c", file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: the entry must not start with a list marker"},
	{name: "add with an empty stdin", args: []string{addCmdName, addedKind, "-"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: the entry is empty"},
	{name: "edit a missing entry", args: []string{editCmdName, addedKind, "3", "x"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: no entry 3 under Added in Unreleased, it has 2"},
	{name: "edit with a bad number", args: []string{editCmdName, addedKind, "one", "x"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error:"},
	{name: "remove a missing kind", args: []string{removeCmdName, fixedKind, "1"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: no Fixed in Unreleased"},
	{name: "release an old version", args: []string{releaseCmdName, "v1.0.0"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: version 1.0.0 must be newer than the newest release 1.0.0"},
	{name: "release with the wrong prefix", args: []string{releaseCmdName, "1.1.0"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: write the version as v1.1.0"},
	{name: "a missing file", args: []string{removeCmdName, addedKind, "1"}, wantCode: 1, wantErr: openError},
}

func TestRun_leavesStdinUnread(t *testing.T) {
	for _, tt := range []struct {
		args             []string
		wantCode         int
		wantOut, wantErr string
	}{
		{args: []string{addCmdName, fixedKind, "-", helpFlag}, wantOut: "Usage: changelog add <kind> <entry>"},
		{args: []string{addCmdName, "improved", "-"}, wantCode: 1, wantErr: "changelog: error: <kind> must be one of"},
		{args: []string{editCmdName, addedKind, "1", "-", "extra"}, wantCode: 1, wantErr: "changelog: error: unexpected argument extra"},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, testEnv(iotest.ErrReader(errors.New("stdin was read")), &stdout, &stderr, time.Now))
			if code != tt.wantCode || !strings.HasPrefix(stdout.String(), tt.wantOut) || !strings.HasPrefix(stderr.String(), tt.wantErr) {
				t.Errorf("exit = %d, stdout = %q, stderr = %q, want exit %d, %q and %q", code, &stdout, &stderr, tt.wantCode, tt.wantOut, tt.wantErr)
			}
		})
	}
}

func TestRun_write(t *testing.T) {
	for _, tt := range writeCases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{}
			if tt.file != "" || tt.empty {
				files[changelogFile] = tt.file
			}
			writeFiles(t, dir, files)
			t.Chdir(dir)
			now := func() time.Time { return time.Date(2026, time.December, 24, 10, 0, 0, 0, time.Local) }
			var stdout, stderr bytes.Buffer
			code := run(tt.args, testEnv(strings.NewReader(tt.stdin), &stdout, &stderr, now))
			got, err := os.ReadFile(changelogFile)
			if (tt.wantFile != "" || tt.empty) && (err != nil || string(got) != tt.wantFile) {
				t.Errorf("file = %q, %v, want %q", got, err, tt.wantFile)
			}
			if code != tt.wantCode || stdout.Len() != 0 || !strings.HasPrefix(stderr.String(), tt.wantErr) || (tt.wantErr == "" && stderr.Len() != 0) {
				t.Errorf("exit = %d, stdout = %q, stderr = %q, want exit %d and %q on stderr", code, &stdout, &stderr, tt.wantCode, tt.wantErr)
			}
		})
	}
}

const searchLog = "## [Unreleased]\n\n### Added\n\n- Dead link detection in docs.\n\n### Fixed\n\n- A crash on empty files.\n  Continuation line.\n\n## [v0.5.0] - 2026-01-02\n\n### Added\n\n- Detects dead links.\n- Another thing entirely.\n\n### Fixed\n\n- Link checker crash.\n"

var searchCases = []struct {
	name, args, wantOut, wantErr string
}{
	{name: "unreleased and released matches", args: "search dead links", wantOut: "v0.5.0 Added 1: Detects dead links.\nUnreleased Added 1: Dead link detection in docs.\nv0.5.0 Fixed 1: Link checker crash.\n"},
	{name: "a multi-line entry", args: "search crash --kind=fixed", wantOut: "v0.5.0 Fixed 1: Link checker crash.\nUnreleased Fixed 1: A crash on empty files.\n  Continuation line.\n"},
	{name: "a kind", args: "search dead links --kind=added", wantOut: "v0.5.0 Added 1: Detects dead links.\nUnreleased Added 1: Dead link detection in docs.\n"},
	{name: "a limit", args: "search dead links --limit=1", wantOut: "v0.5.0 Added 1: Detects dead links.\n"},
	{name: "limit zero", args: "search dead --limit=0", wantErr: "changelog: error: --limit must be at least 1"},
	{name: "no match", args: "search zebra"},
	{name: "a typo", args: "search dead lnks --kind=added", wantOut: "v0.5.0 Added 1: Detects dead links.\nUnreleased Added 1: Dead link detection in docs.\n"},
	{name: "stop words only", args: "search the and", wantErr: "changelog: error: the query has no searchable words"},
	{name: "an unknown kind", args: "search dead --kind=bogus", wantErr: "changelog: error: --kind must be one of"},
}

func TestRun_search(t *testing.T) {
	for _, tt := range searchCases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{changelogFile: searchLog})
			t.Chdir(dir)
			var stdout, stderr bytes.Buffer
			code := run(strings.Fields(tt.args), testEnv(strings.NewReader(""), &stdout, &stderr, time.Now))
			wantCode := 0
			if tt.wantErr != "" {
				wantCode = 1
			}
			if code != wantCode || stdout.String() != tt.wantOut || !strings.HasPrefix(stderr.String(), tt.wantErr) || (tt.wantErr == "" && stderr.Len() != 0) {
				t.Errorf("exit = %d, stdout = %q, stderr = %q, want exit %d, %q and %q", code, &stdout, &stderr, wantCode, tt.wantOut, tt.wantErr)
			}
		})
	}
}

const (
	okChangelog = "ok    CHANGELOG.md passes check"
	okPath      = "ok    changelog is on PATH"
	otherLog    = "log.md"
	okSkill     = "ok    the skill is installed at .claude/skills/changelog/SKILL.md"
)

func readText(path string) string {
	text, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(text)
}

var skill = readText("internal/agents/claude/skill.md")

var doctorCases = []struct {
	name      string
	files     map[string]string
	args      []string
	missing   bool
	wantCode  int
	wantLines []string
}{
	{name: "all ok", files: map[string]string{changelogFile: clean, claude.SkillPath: skill}, wantLines: []string{
		okChangelog, okPath + " (/bin/changelog)", okSkill}},
	{name: "no changelog", files: map[string]string{claude.SkillPath: skill}, wantCode: 1, wantLines: []string{
		"FAIL  CHANGELOG.md does not exist; create it with the init command", okPath, okSkill}},
	{name: "a changelog that cannot be read", files: map[string]string{"CHANGELOG.md/x": "", claude.SkillPath: skill}, wantCode: 1, wantLines: []string{
		"FAIL  CHANGELOG.md cannot be read (", okPath, okSkill}},
	{name: "a changelog with problems", files: map[string]string{changelogFile: "## [1.0.0]\n", claude.SkillPath: skill}, wantCode: 1, wantLines: []string{
		"FAIL  CHANGELOG.md does not pass check; list the problems with the check command", okPath, okSkill}},
	{name: "not on PATH", files: map[string]string{changelogFile: clean, claude.SkillPath: skill}, missing: true, wantCode: 1, wantLines: []string{
		okChangelog, "FAIL  changelog is not on PATH; install it as https://github.com/sviatsviatsviat/opinionated/blob/main/changelog/README.md#install says", okSkill}},
	{name: "no skill", files: map[string]string{changelogFile: clean}, wantCode: 1, wantLines: []string{
		okChangelog, okPath, "FAIL  the skill cannot be read ("}},
	{name: "another skill", files: map[string]string{changelogFile: clean, claude.SkillPath: other}, wantCode: 1, wantLines: []string{
		okChangelog, okPath, "FAIL  .claude/skills/changelog/SKILL.md differs from this binary's skill; replace it with: changelog install claude"}},
	{name: "a skill checked out with CRLF", files: map[string]string{changelogFile: clean, claude.SkillPath: strings.ReplaceAll(skill, "\n", "\r\n")}, wantLines: []string{
		okChangelog, okPath, okSkill}},
	{name: "another changelog", files: map[string]string{otherLog: clean, claude.SkillPath: skill}, args: []string{fileFlag, otherLog}, wantLines: []string{
		"ok    log.md passes check", okPath, okSkill}},
}

func TestRun_doctor(t *testing.T) {
	for _, tt := range doctorCases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, tt.files)
			t.Chdir(dir)
			var stdout, stderr bytes.Buffer
			env := testEnv(strings.NewReader(""), &stdout, &stderr, nil)
			if tt.missing {
				env.lookPath = func(string) (string, error) { return "", errors.New("not found") }
			}
			code := run(append(tt.args, "doctor"), env)
			lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
			if code != tt.wantCode || stderr.Len() != 0 || len(lines) != len(tt.wantLines) {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit %d and %d lines", code, &stdout, &stderr, tt.wantCode, len(tt.wantLines))
			}
			for i, want := range tt.wantLines {
				if !strings.HasPrefix(lines[i], want) {
					t.Errorf("line %d = %q, want it to start with %q", i, lines[i], want)
				}
			}
		})
	}
}

const other = "my own skill\n"

func TestRun_installClaude(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"fresh":    {},
		"existing": {claude.SkillPath: strings.Repeat(other, 100)},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, files)
			t.Chdir(dir)
			var stdout, stderr bytes.Buffer
			code := run([]string{"install", "claude"}, testEnv(strings.NewReader(""), &stdout, &stderr, nil))
			if code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, &stdout, &stderr)
			}
			if got, err := os.ReadFile(claude.SkillPath); err != nil || string(got) != skill {
				t.Fatalf("file = %q, %v", got, err)
			}
		})
	}
}

func TestSkill_namesEveryCommandButInstall(t *testing.T) {
	for _, command := range kong.Must(&app{}).Model.Children {
		if command.Name != "install" && !strings.Contains(skill, "changelog "+command.Name) {
			t.Errorf("the skill does not mention `changelog %s`", command.Name)
		}
	}
}
