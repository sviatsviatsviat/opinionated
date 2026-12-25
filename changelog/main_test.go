package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/alecthomas/kong"
)

const (
	fileFlag           = "--file"
	replaceFlag        = "--replace"
	expectFlag         = "--expect"
	notBError          = "changelog: error: entry 1 under Added does not contain \"b\", it is: a"
	expectMissingError = "changelog: error: give --expect with text the entry contains"
	emptyEntryError    = "changelog: error: the entry is empty"
	withFlag           = "--with"
	helpFlag           = "--help"
	openError          = "changelog: error: open CHANGELOG.md:"
	initCmdName        = "init"
	addCmdName         = "add"
	editCmdName        = "edit"
	removeCmdName      = "remove"
	releaseCmdName     = "release"
	yankCmdName        = "yank"
	clean              = "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- c\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	help               = "Usage: changelog <command> [flags]"
	twoReleases        = "## [Unreleased]\n\n## [v1.1.0] - 2026-01-03\n\n- b\n\n## [v1.0.0] - 2026-01-02\n\n- a\n"
	changelogFile      = "CHANGELOG.md"
	packageFile        = "package.json"
	package100         = `{"version": "1.0.0"}`
	docsLog            = "docs/log.md"
	checkCmdName       = "check"
	showCmdName        = "show"
	helpCmdName        = "help"
	installCmdName     = "install"
	kindAdded          = "--kind=added"
	rawFlag            = "--raw"
	release100         = "v1.0.0"
	entryOne           = "--entry=1"
)

var longEntry = strings.Repeat("x", 401)

func withEntry(old, format, entry string) string {
	return strings.Replace(base, old, fmt.Sprintf(format, entry), 1)
}

func cutLine(prefix string) string {
	return fmt.Sprintf("%s: %s…\n", prefix, strings.Repeat("x", 72))
}

var checkNpm = []string{checkCmdName, "npm"}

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
	{name: "check reports an entry repeated under Unreleased", args: []string{checkCmdName}, files: map[string]string{changelogFile: "## [Unreleased]\n\n### Added\n\n- a\n- a\n"}, wantCode: 1,
		wantOut: "CHANGELOG.md:6: entry 2 under Added repeats entry 1\n"},
	{name: "check a file by path", args: []string{fileFlag, docsLog, "check"}, files: map[string]string{docsLog: "## [Unreleased]\n### Added\n### Added\n"}, wantCode: 1,
		wantOut: "docs/log.md:3: \"### Added\" appears twice in the section\n"},
	{name: "check a missing file", args: []string{checkCmdName}, wantCode: 1, wantErr: openError},
	{name: "check npm passes silently", args: checkNpm, files: map[string]string{changelogFile: clean, packageFile: package100}},
	{name: "check npm next to the changelog", args: []string{fileFlag, docsLog, checkCmdName, "npm"}, files: map[string]string{docsLog: clean, "docs/package.json": package100, packageFile: `{"version": "3.0.0"}`}},
	{name: "check npm with another version", args: checkNpm, files: map[string]string{changelogFile: clean, packageFile: `{"version": "1.1.0"}`}, wantCode: 1,
		wantOut: "package.json: version 1.1.0 must equal the newest release 1.0.0 of the changelog\n"},
	{name: "check npm with an older version", args: checkNpm, files: map[string]string{changelogFile: twoReleases, packageFile: package100}, wantCode: 1,
		wantOut: "package.json: version 1.0.0 must equal the newest release 1.1.0 of the changelog\n"},
	{name: "check npm without a version", args: checkNpm, files: map[string]string{changelogFile: clean, packageFile: "{}"}, wantCode: 1,
		wantOut: "package.json: has no \"version\"\n"},
	{name: "check npm before the first release", args: checkNpm, files: map[string]string{changelogFile: "## [Unreleased]\n", packageFile: "{}"}},
	{name: "check npm with an invalid newest heading", args: checkNpm, files: map[string]string{changelogFile: strings.Replace(twoReleases, " - 2026-01-03", "", 1), packageFile: `{"version": "1.1.0"}`}, wantCode: 1,
		wantOut: "CHANGELOG.md:3: \"## [v1.1.0]\" must be \"## [vX.Y.Z] - YYYY-MM-DD\"\n"},
	{name: "check npm without package.json", args: checkNpm, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: open package.json:"},
	{name: "check npm with a broken package.json", args: checkNpm, files: map[string]string{changelogFile: clean, packageFile: "{"}, wantCode: 1, wantErr: "changelog: error: package.json: "},
	{name: "check an unknown package", args: []string{checkCmdName, "cargo"}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: [<package>] must be one of"},
	{name: "show Unreleased by default", args: []string{showCmdName}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n1. a\n2. b\n\n### Fixed\n\n1. c\n"},
	{name: "show raw", args: []string{showCmdName, rawFlag}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n- a\n- b\n\n### Fixed\n\n- c\n"},
	{name: "show a version", args: []string{showCmdName, "1.0.0"}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n1. d\n"},
	{name: "show a kind", args: []string{showCmdName, kindAdded}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n1. a\n2. b\n"},
	{name: "show the last kind raw", args: []string{showCmdName, "--kind=fixed", rawFlag}, files: map[string]string{changelogFile: clean}, wantOut: "### Fixed\n\n- c\n"},
	{name: "show a kind of a version", args: []string{showCmdName, release100, kindAdded}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n1. d\n"},
	{name: "show an absent kind", args: []string{showCmdName, "--kind=removed"}, files: map[string]string{changelogFile: clean}},
	{name: "show a repeated kind", args: []string{showCmdName, kindAdded}, files: map[string]string{changelogFile: "## [Unreleased]\n\nIntro.\n\n### added\n\n- a\n\n### Fixed\n\n- b\n\n### Added\n\n- c\n\n[x]: https://example.com\n"},
		wantOut: "### added\n\n1. a\n\n### Added\n\n1. c\n"},
	{name: "show an unknown kind", args: []string{showCmdName, "--kind=misc"}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: --kind must be one of"},
	{name: "show an empty section", args: []string{showCmdName}, files: map[string]string{changelogFile: "## [Unreleased]\n\n## [1.0.0] - 2026-01-02\n"}},
	{name: "show an absent section", args: []string{showCmdName, "2.0.0"}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: CHANGELOG.md has no section \"2.0.0\"\n"},
	{name: "show one entry", args: []string{showCmdName, kindAdded, "--entry=2"}, files: map[string]string{changelogFile: clean}, wantOut: "2. b\n"},
	{name: "show one entry raw", args: []string{showCmdName, kindAdded, "--entry=2", rawFlag}, files: map[string]string{changelogFile: clean}, wantOut: "b\n"},
	{name: "show one entry of a version", args: []string{showCmdName, release100, kindAdded, entryOne, rawFlag}, files: map[string]string{changelogFile: clean}, wantOut: "d\n"},
	{name: "show one entry with continuation lines", args: []string{showCmdName, "--kind=fixed", entryOne, rawFlag}, files: map[string]string{changelogFile: "## [Unreleased]\n\n### Fixed\n\n- a `x`\n  more\n- b\n"}, wantOut: "a `x`\n  more\n"},
	{name: "show an entry that does not exist", args: []string{showCmdName, kindAdded, "--entry=3"}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: no entry 3 under Added in Unreleased, it has 2\n"},
	{name: "show entry zero", args: []string{showCmdName, kindAdded, "--entry=0"}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: no entry 0 under Added in Unreleased, it has 2\n"},
	{name: "show an entry of an absent kind", args: []string{showCmdName, "--kind=removed", entryOne}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: no Removed in Unreleased\n"},
	{name: "show an entry without a kind", args: []string{showCmdName, entryOne}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: --entry needs --kind, as entries are numbered in every kind\n"},
	{name: "show a missing file", args: []string{showCmdName}, wantCode: 1, wantErr: openError},
	{name: "no command", wantCode: 1, wantErr: "changelog: error: expected one of"},
	{name: "unknown command", args: []string{"nosuch"}, wantCode: 1, wantErr: "changelog: error: unexpected argument nosuch"},
	{name: "unknown flag", args: []string{checkCmdName, "--nosuch"}, wantCode: 1, wantErr: "changelog: error: unknown flag --nosuch"},
	{name: "help", args: []string{helpFlag}, wantHelp: help},
	{name: "help for an unknown command", args: []string{helpCmdName, "nosuch"}, wantCode: 1, wantErr: "changelog: error: unexpected argument nosuch"},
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
	withFixed = "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- x\n\n## [v1.0.0] - 2026-01-02\n\n### Fixed\n\n- b\n"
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
	wantOut  string
	wantErr  string
}{
	{name: addCmdName, args: []string{addCmdName, addedKind, "c"}, file: base, wantFile: strings.Replace(base, "- b\n", "- b\n- c\n", 1), wantOut: "added 3: c\n"},
	{name: "add of a long entry warns on stderr", args: []string{addCmdName, addedKind, longEntry}, file: base, wantFile: withEntry("- b\n", "- b\n- %s\n", longEntry), wantOut: cutLine("added 3"), wantErr: "changelog: warning: added 3 has 401 characters, more than 400: "},
	{name: "add of an entry of 400 characters does not warn", args: []string{addCmdName, addedKind, longEntry[1:]}, file: base, wantFile: withEntry("- b\n", "- b\n- %s\n", longEntry[1:]), wantOut: cutLine("added 3")},
	{name: "edit to a long entry warns on stderr", args: []string{editCmdName, addedKind, "2", expectFlag, "b", longEntry}, file: base, wantFile: withEntry("- b\n", "- %s\n", longEntry), wantOut: cutLine("added 2"), wantErr: "changelog: warning: added 2 has 401 characters, more than 400: "},
	{name: "edit --replace to a long entry warns on stderr", args: []string{editCmdName, addedKind, "2", expectFlag, "b", replaceFlag, "b", withFlag, longEntry}, file: base, wantFile: withEntry("- b\n", "- %s\n", longEntry), wantOut: cutLine("added 2"), wantErr: "changelog: warning: added 2 has 401 characters, more than 400: "},
	{name: "edit of an entry that stays long still warns", args: []string{editCmdName, addedKind, "1", expectFlag, "x", longEntry + "y"}, file: withEntry("- a\n", "- %s\n", longEntry), wantFile: withEntry("- a\n", "- %sy\n", longEntry), wantOut: cutLine("added 1"), wantErr: "changelog: warning: added 1 has 402 characters, more than 400: "},
	{name: "add from stdin", args: []string{addCmdName, fixedKind, "-"}, stdin: "uses `x`\n", file: base, wantFile: strings.Replace(base, "\n## [v1.0.0]", "\n### Fixed\n\n- uses `x`\n\n## [v1.0.0]", 1), wantOut: "fixed 1: uses `x`\n"},
	{name: "add cuts a long entry to one line", args: []string{addCmdName, fixedKind, "-"}, stdin: "`check` no longer fails on a file without a final newline, and names the line.\n", file: base, wantFile: strings.Replace(base, "\n## [v1.0.0]", "\n### Fixed\n\n- `check` no longer fails on a file without a final newline, and names the line.\n\n## [v1.0.0]", 1), wantOut: "fixed 1: `check` no longer fails on a file without a final newline, and names the…\n"},
	{name: "remove the last entry of a kind", args: []string{removeCmdName, fixedKind, "1", expectFlag, "c"}, file: strings.Replace(base, "\n## [v1.0.0]", "\n### Fixed\n\n- c\n  d\n\n## [v1.0.0]", 1), wantFile: base, wantOut: "removed fixed 1: c d\n"},
	{name: "add to a missing --file", args: []string{fileFlag, otherLog, addCmdName, addedKind, "c"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: open log.md:"},
	{name: "add an entry that is already there", args: []string{addCmdName, addedKind, "b"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: the entry is already there as added 2: b\n"},
	{name: "add the same text to another kind that exists", args: []string{addCmdName, fixedKind, "b"}, file: withFixed, wantFile: strings.Replace(withFixed, "- x\n", "- x\n- b\n", 1), wantOut: "fixed 2: b\n"},
	{name: editCmdName, args: []string{editCmdName, addedKind, "2", expectFlag, "b", "B"}, file: base, wantFile: strings.Replace(base, "- b", "- B", 1), wantOut: "added 2: B\n"},
	{name: "edit from stdin", args: []string{editCmdName, addedKind, "1", expectFlag, "a", "-"}, stdin: " A \n", file: base, wantFile: strings.Replace(base, "- a", "- A", 1), wantOut: "added 1: A\n"},
	{name: "edit a part", args: []string{editCmdName, addedKind, "2", expectFlag, "b", replaceFlag, "b", withFlag, "B"}, file: base, wantFile: strings.Replace(base, "- b", "- B", 1), wantOut: "added 2: B\n"},
	{name: "edit a part and delete it", args: []string{editCmdName, addedKind, "1", expectFlag, "a", replaceFlag, "a ", withFlag, ""}, file: "## [Unreleased]\n\n### Added\n\n- a b\n", wantFile: "## [Unreleased]\n\n### Added\n\n- b\n", wantOut: "added 1: b\n"},
	{name: "edit a part that deletes the whole entry", args: []string{editCmdName, addedKind, "2", expectFlag, "b", replaceFlag, "b", withFlag, ""}, file: base, wantFile: base, wantCode: 1, wantErr: emptyEntryError},
	{name: "edit a part with the text from stdin", args: []string{editCmdName, addedKind, "1", expectFlag, "a", replaceFlag, "a", withFlag, "-"}, stdin: "`A`\n", file: base, wantFile: strings.Replace(base, "- a", "- `A`", 1), wantOut: "added 1: `A`\n"},
	{name: "edit a part found by stdin", args: []string{editCmdName, addedKind, "1", expectFlag, "a", replaceFlag, "-", withFlag, "A"}, stdin: "a\n", file: base, wantFile: strings.Replace(base, "- a", "- A", 1), wantOut: "added 1: A\n"},
	{name: "edit a part with both from stdin", args: []string{editCmdName, addedKind, "1", expectFlag, "a", replaceFlag, "-", withFlag, "-"}, stdin: "a", file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: --replace and --with cannot both read stdin"},
	{name: "edit a part that is missing", args: []string{editCmdName, addedKind, "1", expectFlag, "a", replaceFlag, "z", withFlag, "x"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: the text to replace \"z\" was found 0 times in entry 1 under Added, want exactly once; the entry is: a"},
	{name: "edit a part without --with", args: []string{editCmdName, addedKind, "1", expectFlag, "a", replaceFlag, "a"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error:"},
	{name: "edit a part and the entry", args: []string{editCmdName, addedKind, "1", expectFlag, "a", "x", replaceFlag, "a", withFlag, "b"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: give <entry> or --replace with --with, not both"},
	{name: "edit with an empty --replace", args: []string{editCmdName, addedKind, "1", expectFlag, "a", replaceFlag, "", withFlag, "b"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: the text to replace is empty"},
	{name: "edit with an empty entry", args: []string{editCmdName, addedKind, "1", expectFlag, "a", ""}, file: base, wantFile: base, wantCode: 1, wantErr: emptyEntryError},
	{name: "edit with an empty --replace and --with", args: []string{editCmdName, addedKind, "1", expectFlag, "a", replaceFlag, "", withFlag, ""}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: the text to replace is empty"},
	{name: "edit without an entry", args: []string{editCmdName, addedKind, "1"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: expected <entry> or --replace with --with"},
	{name: removeCmdName, args: []string{removeCmdName, addedKind, "1", expectFlag, "a"}, file: base, wantFile: strings.Replace(base, "- a\n", "", 1), wantOut: "removed added 1: a\n"},
	{name: "remove an entry that holds the expected text", args: []string{removeCmdName, addedKind, "1", expectFlag, "a"}, file: base, wantFile: strings.Replace(base, "- a\n", "", 1), wantOut: "removed added 1: a\n"},
	{name: "remove an entry that is not the expected one", args: []string{removeCmdName, addedKind, "1", expectFlag, "b"}, file: base, wantFile: base, wantCode: 1, wantErr: notBError},
	{name: "remove with an empty --expect", args: []string{removeCmdName, addedKind, "1", expectFlag, ""}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: the text to expect is empty"},
	{name: "remove with --expect from stdin", args: []string{removeCmdName, addedKind, "1", expectFlag, "-"}, stdin: "a", file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: --expect does not read stdin"},
	{name: "remove without --expect", args: []string{removeCmdName, addedKind, "1"}, file: base, wantFile: base, wantCode: 1, wantErr: expectMissingError},
	{name: "edit without --expect", args: []string{editCmdName, addedKind, "1", "x"}, file: base, wantFile: base, wantCode: 1, wantErr: expectMissingError},
	{name: "edit with an entry that is not the expected one", args: []string{editCmdName, addedKind, "1", expectFlag, "b", "x"}, file: base, wantFile: base, wantCode: 1, wantErr: notBError},
	{name: "edit with --expect from stdin", args: []string{editCmdName, addedKind, "1", expectFlag, "-", "x"}, stdin: "a", file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: --expect does not read stdin"},
	{name: "edit a part that is not the expected entry", args: []string{editCmdName, addedKind, "1", replaceFlag, "a", withFlag, "x", expectFlag, "b"}, file: base, wantFile: base, wantCode: 1, wantErr: notBError},
	{name: "edit a part with --expect", args: []string{editCmdName, addedKind, "1", replaceFlag, "a", withFlag, "x", expectFlag, "a"}, file: base, wantFile: strings.Replace(base, "- a", "- x", 1), wantOut: "added 1: x\n"},
	{name: releaseCmdName, args: []string{releaseCmdName, "v1.1.0"}, file: base, wantFile: strings.Replace(base, "## [Unreleased]\n", "## [Unreleased]\n\n## [v1.1.0] - 2026-12-24\n", 1)},
	{name: yankCmdName, args: []string{yankCmdName, "1.0.0"}, file: base, wantFile: strings.Replace(base, "2026-01-02", "2026-01-02 [YANKED]", 1)},
	{name: "yank a missing release", args: []string{yankCmdName, "2.0.0"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: there is no release \"2.0.0\""},
	{name: initCmdName, args: []string{initCmdName}, wantFile: initFile},
	{name: "init on an existing file", args: []string{initCmdName}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: CHANGELOG.md already exists"},
	{name: "init on an existing empty file", args: []string{initCmdName}, empty: true, wantCode: 1, wantErr: "changelog: error: CHANGELOG.md already exists"},
	{name: "init in a missing directory", args: []string{fileFlag, "missing/CHANGELOG.md", initCmdName}, wantCode: 1, wantErr: "changelog: error: open missing/CHANGELOG.md:"},
	{name: "add with a bad kind", args: []string{addCmdName, "improved", "c"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: <kind> must be one of"},
	{name: "add with a bad entry", args: []string{addCmdName, addedKind, "-"}, stdin: "- c", file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: the entry must not start with a list marker"},
	{name: "add with an empty stdin", args: []string{addCmdName, addedKind, "-"}, file: base, wantFile: base, wantCode: 1, wantErr: emptyEntryError},
	{name: "edit a missing entry", args: []string{editCmdName, addedKind, "3", expectFlag, "a", "x"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: no entry 3 under Added in Unreleased, it has 2"},
	{name: "edit with a bad number", args: []string{editCmdName, addedKind, "one", expectFlag, "a", "x"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error:"},
	{name: "remove a missing kind", args: []string{removeCmdName, fixedKind, "1", expectFlag, "a"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: no Fixed in Unreleased"},
	{name: "release an old version", args: []string{releaseCmdName, release100}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: version 1.0.0 must be newer than the newest release 1.0.0"},
	{name: "release with the wrong prefix", args: []string{releaseCmdName, "1.1.0"}, file: base, wantFile: base, wantCode: 1, wantErr: "changelog: error: write the version as v1.1.0"},
	{name: "a missing file", args: []string{removeCmdName, addedKind, "1", expectFlag, "a"}, wantCode: 1, wantErr: openError},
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

// The text of one entry that show --raw prints is what edit takes on stdin.
func TestRun_showEntryToEdit(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFiles(t, ".", map[string]string{changelogFile: "## [Unreleased]\n\n### Added\n\n- uses `x`, a-b\n- other\n"})
	var shown bytes.Buffer
	if code := run([]string{showCmdName, kindAdded, entryOne, rawFlag}, testEnv(strings.NewReader(""), &shown, io.Discard, time.Now)); code != 0 {
		t.Fatalf("show exit = %d", code)
	}
	var stderr bytes.Buffer
	if code := run([]string{editCmdName, addedKind, "1", expectFlag, "uses", "-"}, testEnv(&shown, io.Discard, &stderr, time.Now)); code != 0 {
		t.Fatalf("edit exit = %d, stderr = %q", code, &stderr)
	}
	if got := readText(changelogFile); got != "## [Unreleased]\n\n### Added\n\n- uses `x`, a-b\n- other\n" {
		t.Errorf("file after the round trip = %q", got)
	}
}

// The number that add prints is the one that edit and remove take.
func TestRun_addPrintsTheNumberForEditAndRemove(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFiles(t, ".", map[string]string{changelogFile: base})
	var out, stderr bytes.Buffer
	run0 := func(args ...string) string {
		t.Helper()
		out.Reset()
		if code := run(args, testEnv(strings.NewReader(""), &out, &stderr, time.Now)); code != 0 {
			t.Fatalf("%v exit = %d, stderr = %q", args, code, &stderr)
		}
		return out.String()
	}
	if got := run0(addCmdName, addedKind, "c"); got != "added 3: c\n" {
		t.Fatalf("add printed %q", got)
	}
	if got := run0(editCmdName, addedKind, "3", expectFlag, "c", "C"); got != "added 3: C\n" {
		t.Fatalf("edit printed %q", got)
	}
	if got := run0(removeCmdName, addedKind, "3", expectFlag, "C"); got != "removed added 3: C\n" {
		t.Fatalf("remove printed %q", got)
	}
	if got := readText(changelogFile); got != base {
		t.Errorf("file = %q, want %q", got, base)
	}
}

// A number from before a removal names another entry now; every form of edit and remove must fail then and leave the file as it was.
func TestRun_staleEntryNumber(t *testing.T) {
	const second = "Second"
	const three = "## [Unreleased]\n\n### Fixed\n\n- First.\n- Second.\n- Third.\n"
	const afterRemoval = "## [Unreleased]\n\n### Fixed\n\n- Second.\n- Third.\n"
	stale := "changelog: error: entry 2 under Fixed does not contain \"Second\", it is: Third."
	missing := expectMissingError + ", as a number that shifted after a removal names another entry; entry 2 under Fixed is: Third."
	for _, tt := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "edit as in the issue", args: []string{editCmdName, fixedKind, "2", "Second, reworded."}, wantErr: missing},
		{name: "edit with a stale --expect", args: []string{editCmdName, fixedKind, "2", expectFlag, second, "Second, reworded."}, wantErr: stale},
		{name: "edit --replace of a text the shifted entry also has", args: []string{editCmdName, fixedKind, "2", replaceFlag, ".", withFlag, "!"}, wantErr: missing},
		{name: "edit --replace with a stale --expect", args: []string{editCmdName, fixedKind, "2", expectFlag, second, replaceFlag, ".", withFlag, "!"}, wantErr: stale},
		{name: "remove without --expect", args: []string{removeCmdName, fixedKind, "2"}, wantErr: missing},
		{name: "remove with a stale --expect", args: []string{removeCmdName, fixedKind, "2", expectFlag, second}, wantErr: stale},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{changelogFile: three})
			t.Chdir(dir)
			var stdout, stderr bytes.Buffer
			if code := run([]string{removeCmdName, fixedKind, "1", expectFlag, "First"}, testEnv(strings.NewReader(""), &stdout, &stderr, time.Now)); code != 0 {
				t.Fatalf("remove exit = %d, stderr = %q", code, &stderr)
			}
			code := run(tt.args, testEnv(strings.NewReader(""), &stdout, &stderr, time.Now))
			got, err := os.ReadFile(changelogFile)
			if code != 1 || !strings.HasPrefix(stderr.String(), tt.wantErr) || err != nil || string(got) != afterRemoval {
				t.Errorf("exit = %d, stderr = %q, file = %q, %v, want exit 1, %q and file %q", code, &stderr, got, err, tt.wantErr, afterRemoval)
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
			if code != tt.wantCode || stdout.String() != tt.wantOut || !strings.HasPrefix(stderr.String(), tt.wantErr) || (tt.wantErr == "" && stderr.Len() != 0) {
				t.Errorf("exit = %d, stdout = %q, stderr = %q, want exit %d, %q and %q on stderr", code, &stdout, &stderr, tt.wantCode, tt.wantOut, tt.wantErr)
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
	okPlugin    = "ok    the Claude Code plugin is installed ("
	noPlugin    = "FAIL  the Claude Code plugin is not installed for this directory; install it with: changelog install claude"
	installed   = `[{"id": "changelog@opinionated", "version": "$OWN", "enabled": true, "projectPath": "$HERE"}]`
)

var (
	errFake    = errors.New("fake error")
	cleanFiles = map[string]string{changelogFile: clean}
)

func readText(path string) string {
	text, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(text)
}

var doctorCases = []struct {
	name      string
	files     map[string]string
	args      []string
	missing   bool
	plugins   string
	claudeErr error
	wantCode  int
	wantLines []string
}{
	{name: "all ok", files: cleanFiles, plugins: installed, wantLines: []string{okChangelog, okPath + " (/bin/changelog)", okPlugin}},
	{name: "no changelog", plugins: installed, wantCode: 1, wantLines: []string{
		"FAIL  CHANGELOG.md does not exist; create it with the init command", okPath, okPlugin}},
	{name: "a changelog that cannot be read", files: map[string]string{"CHANGELOG.md/x": ""}, plugins: installed, wantCode: 1, wantLines: []string{
		"FAIL  CHANGELOG.md cannot be read (", okPath, okPlugin}},
	{name: "a changelog with problems", files: map[string]string{changelogFile: "## [1.0.0]\n"}, plugins: installed, wantCode: 1, wantLines: []string{
		"FAIL  CHANGELOG.md does not pass check; list the problems with the check command", okPath, okPlugin}},
	{name: "not on PATH", files: cleanFiles, missing: true, plugins: installed, wantCode: 1, wantLines: []string{
		okChangelog, "FAIL  changelog is not on PATH; install it as https://github.com/sviatsviatsviat/opinionated/blob/main/changelog/README.md#install says", okPlugin}},
	{name: "another changelog", files: map[string]string{otherLog: clean}, args: []string{fileFlag, otherLog}, plugins: installed, wantLines: []string{
		"ok    log.md passes check", okPath, okPlugin}},
	{name: "a plugin for all projects", files: cleanFiles, plugins: `[{"id": "changelog@opinionated", "version": "$OWN", "enabled": true}]`, wantLines: []string{
		okChangelog, okPath, okPlugin}},
	{name: "no plugin", files: cleanFiles, plugins: `[{"id": "other@opinionated", "version": "$OWN", "enabled": true}]`, wantCode: 1, wantLines: []string{
		okChangelog, okPath, noPlugin}},
	{name: "a disabled plugin", files: cleanFiles, plugins: `[{"id": "changelog@opinionated", "version": "$OWN", "enabled": false, "projectPath": "$HERE"}]`, wantCode: 1, wantLines: []string{
		okChangelog, okPath, "FAIL  the Claude Code plugin is disabled; enable it with: claude plugin enable changelog@opinionated"}},
	{name: "the plugin of another project", files: map[string]string{changelogFile: clean, "other/x": ""}, plugins: `[{"id": "changelog@opinionated", "version": "$OWN", "enabled": true, "projectPath": "$HERE/other"}]`, wantCode: 1, wantLines: []string{
		okChangelog, okPath, noPlugin}},
	{name: "the plugin of a deleted project", files: cleanFiles, plugins: `[{"id": "changelog@opinionated", "version": "$OWN", "enabled": true, "projectPath": "$HERE/gone"}]`, wantCode: 1, wantLines: []string{
		okChangelog, okPath, noPlugin}},
	{name: "an older plugin for all projects before the current one", files: cleanFiles, plugins: `[{"id": "changelog@opinionated", "version": "0.0.1", "scope": "user", "enabled": true}, {"id": "changelog@opinionated", "version": "$OWN", "scope": "project", "enabled": true, "projectPath": "$HERE"}]`, wantCode: 1, wantLines: []string{
		okChangelog, okPath, "FAIL  the Claude Code plugin is 0.0.1 but changelog is $OWN; update changelog if it is older, then use: changelog install claude, then: claude plugin update changelog@opinionated --scope=user\n"}},
	{name: "an older plugin", files: cleanFiles, plugins: `[{"id": "changelog@opinionated", "version": "0.0.1", "scope": "project", "enabled": true, "projectPath": "$HERE"}]`, wantCode: 1, wantLines: []string{
		okChangelog, okPath, "FAIL  the Claude Code plugin is 0.0.1 but changelog is $OWN; update changelog if it is older, then use: changelog install claude\n"}},
	{name: "a failing claude", files: cleanFiles, claudeErr: errFake, wantCode: 1, wantLines: []string{
		okChangelog, okPath, "FAIL  the Claude Code plugin cannot be checked (fake error); "}},
	{name: "a list that is not JSON", files: cleanFiles, plugins: "none", wantCode: 1, wantLines: []string{
		okChangelog, okPath, "FAIL  the Claude Code plugin cannot be checked (claude plugin list --json: "}},
}

func ownVersion(t *testing.T) string {
	t.Helper()
	var manifest struct{ Version string }
	if err := json.Unmarshal(pluginManifest, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest.Version
}

func TestRun_version(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"version"}, testEnv(strings.NewReader(""), &stdout, &stderr, nil))
	if want := fmt.Sprintf("v%s\n", ownVersion(t)); code != 0 || stdout.String() != want || stderr.Len() != 0 {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want stdout %q", code, &stdout, &stderr, want)
	}
}

func TestRun_help(t *testing.T) {
	for _, command := range [][]string{nil, {showCmdName}, {addCmdName}, {installCmdName}, {installCmdName, "claude"}} {
		t.Run(strings.Join(command, " "), func(t *testing.T) {
			var want, stdout, stderr bytes.Buffer
			run(append(slices.Clone(command), helpFlag), testEnv(strings.NewReader(""), &want, &stderr, nil))
			code := run(append([]string{helpCmdName}, command...), testEnv(strings.NewReader(""), &stdout, &stderr, nil))
			if code != 0 || want.Len() == 0 || stdout.String() != want.String() || stderr.Len() != 0 {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want stdout %q", code, &stdout, &stderr, &want)
			}
		})
	}
}

func TestRun_doctor(t *testing.T) {
	own := ownVersion(t)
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
			// With / the path needs no escaping in JSON.
			expand := strings.NewReplacer("$HERE", filepath.ToSlash(dir), "$OWN", own).Replace
			env.claude = func(command *exec.Cmd) ([]byte, error) {
				if got := strings.Join(command.Args, " "); got != "claude plugin list --json" {
					t.Errorf("ran %s", got)
				}
				return []byte(expand(tt.plugins)), tt.claudeErr
			}
			code := run(append(tt.args, "doctor"), env)
			lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
			if code != tt.wantCode || stderr.Len() != 0 || len(lines) != len(tt.wantLines) {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit %d and %d lines", code, &stdout, &stderr, tt.wantCode, len(tt.wantLines))
			}
			for i, want := range tt.wantLines {
				// A want that ends in a line break is the whole line.
				if want = expand(want); !strings.HasPrefix(fmt.Sprintln(lines[i]), want) {
					t.Errorf("line %d = %q, want it to start with %q", i, lines[i], want)
				}
			}
		})
	}
}

func TestRun_installClaude(t *testing.T) {
	all := []string{
		fmt.Sprintf("claude plugin marketplace add sviatsviatsviat/opinionated@changelog/v%s --scope=project", ownVersion(t)),
		"claude plugin install changelog@opinionated --scope=project",
		"claude plugin update changelog@opinionated --scope=project",
	}
	// The command that fails, len(all) for none.
	for failing := range len(all) + 1 {
		t.Run(strconv.Itoa(failing), func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var calls []string
			env := testEnv(strings.NewReader(""), &stdout, &stderr, nil)
			env.claude = func(command *exec.Cmd) ([]byte, error) {
				calls = append(calls, strings.Join(command.Args, " "))
				if len(calls) == failing+1 {
					return nil, errFake
				}
				return []byte("done\n"), nil
			}
			wantCode, wantCalls, wantStderr := 1, all[:min(failing+1, len(all))], "changelog: error: fake error\n"
			if failing == len(all) {
				wantCode, wantStderr = 0, ""
			}
			code := run([]string{installCmdName, "claude"}, env)
			if code != wantCode || stdout.Len() != 0 || stderr.String() != wantStderr {
				t.Errorf("exit = %d, stdout = %q, stderr = %q, want exit %d and stderr %q", code, &stdout, &stderr, wantCode, wantStderr)
			}
			if !slices.Equal(calls, wantCalls) {
				t.Errorf("ran %q, want %q", calls, wantCalls)
			}
		})
	}
}

func TestSkill_namesEveryCommandButInstall(t *testing.T) {
	skill := readText("plugin/skills/changelog/SKILL.md")
	for _, command := range kong.Must(&app{}).Model.Children {
		if command.Name != installCmdName && !strings.Contains(skill, "changelog "+command.Name) {
			t.Errorf("the skill does not mention `changelog %s`", command.Name)
		}
	}
}
