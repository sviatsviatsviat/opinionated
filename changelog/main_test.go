package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	clean         = "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- c\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	help          = "Usage: changelog <command> [flags]"
	changelogFile = "CHANGELOG.md"
	packageFlag   = "--package-json=package.json"
	checkCmdName  = "check"
	packageFile   = "package.json"
	showCmdName   = "show"
	firstTag      = "v1.0.0"
	gitTag        = "tag"
)

func fakeTags(tags []string, err error, dirs *[]string) func(string) ([]string, error) {
	return func(dir string) ([]string, error) {
		*dirs = append(*dirs, dir)
		return tags, err
	}
}

var runCases = []struct {
	name     string
	args     []string
	files    map[string]string
	tags     []string
	tagsErr  error
	wantDirs []string
	wantCode int
	wantOut  string
	wantErr  string
	wantHelp string
}{
	{name: "check passes silently", args: []string{checkCmdName}, files: map[string]string{changelogFile: clean}},
	{name: "check with findings", args: []string{checkCmdName}, files: map[string]string{changelogFile: "## [1.0.0]\n"}, wantCode: 1,
		wantOut: "CHANGELOG.md:1: the first section must be \"## [Unreleased]\"\nCHANGELOG.md:1: \"## [1.0.0]\" must be \"## [X.Y.Z] - YYYY-MM-DD\"\n"},
	{name: "check a file by path", args: []string{"--file", "docs/log.md", "check"}, files: map[string]string{"docs/log.md": "## [Unreleased]\n### Added\n### Added\n"}, wantCode: 1,
		wantOut: "docs/log.md:3: \"### Added\" appears twice in the section\n"},
	{name: "check a missing file", args: []string{checkCmdName}, wantCode: 1, wantErr: "changelog: error: open CHANGELOG.md:"},
	{name: "package version equals", args: []string{checkCmdName, packageFlag}, files: map[string]string{changelogFile: clean, packageFile: `{"version": "1.0.0"}`}},
	{name: "package version differs", args: []string{checkCmdName, packageFlag}, files: map[string]string{changelogFile: clean, packageFile: `{"version": "1.1.0"}`}, wantCode: 1,
		wantOut: "package.json: version 1.1.0 must equal the newest release 1.0.0 of the changelog\n"},
	{name: "package without version", args: []string{checkCmdName, packageFlag}, files: map[string]string{changelogFile: clean, packageFile: `{}`}, wantCode: 1,
		wantOut: "package.json: has no \"version\"\n"},
	{name: "package.json is not JSON", args: []string{checkCmdName, packageFlag}, files: map[string]string{changelogFile: clean, packageFile: `{`}, wantCode: 1, wantErr: "changelog: error: package.json:"},
	{name: "package.json is missing", args: []string{checkCmdName, packageFlag}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: open package.json:"},
	{name: "tags have sections", args: []string{checkCmdName, "--git-tags=v"}, files: map[string]string{changelogFile: clean}, tags: []string{firstTag}, wantDirs: []string{"."}},
	{name: "a tag without a section", args: []string{"--file", "sub/CHANGELOG.md", "check", "--git-tags", "v"}, files: map[string]string{"sub/CHANGELOG.md": clean}, tags: []string{firstTag, "v0.9.0"}, wantDirs: []string{"sub"}, wantCode: 1,
		wantOut: "sub/CHANGELOG.md: tag v0.9.0 has no release section\n"},
	{name: "an empty tag prefix checks bare tags", args: []string{checkCmdName, "--git-tags="}, files: map[string]string{changelogFile: clean}, tags: []string{"0.9.0", "v0.8.0"}, wantDirs: []string{"."}, wantCode: 1,
		wantOut: "CHANGELOG.md: tag 0.9.0 has no release section\n"},
	{name: "an empty package.json path", args: []string{checkCmdName, "--package-json="}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: --package-json must not be empty"},
	{name: "git fails", args: []string{checkCmdName, "--git-tags=v"}, files: map[string]string{changelogFile: clean}, tagsErr: errors.New("not a git repository"), wantDirs: []string{"."}, wantCode: 1, wantErr: "changelog: error: not a git repository\n"},
	{name: "show Unreleased by default", args: []string{showCmdName}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n1. a\n2. b\n\n### Fixed\n\n1. c\n"},
	{name: "show raw", args: []string{showCmdName, "--raw"}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n- a\n- b\n\n### Fixed\n\n- c\n"},
	{name: "show a version", args: []string{showCmdName, "1.0.0"}, files: map[string]string{changelogFile: clean}, wantOut: "### Added\n\n1. d\n"},
	{name: "show an empty section", args: []string{showCmdName}, files: map[string]string{changelogFile: "## [Unreleased]\n\n## [1.0.0] - 2026-01-02\n"}},
	{name: "show an absent section", args: []string{showCmdName, "2.0.0"}, files: map[string]string{changelogFile: clean}, wantCode: 1, wantErr: "changelog: error: CHANGELOG.md has no section \"2.0.0\"\n"},
	{name: "show a missing file", args: []string{showCmdName}, wantCode: 1, wantErr: "changelog: error: open CHANGELOG.md:"},
	{name: "no command", wantCode: 1, wantErr: "changelog: error: expected one of"},
	{name: "unknown command", args: []string{"add"}, wantCode: 1, wantErr: "changelog: error: unexpected argument add"},
	{name: "unknown flag", args: []string{checkCmdName, "--nosuch"}, wantCode: 1, wantErr: "changelog: error: unknown flag --nosuch"},
	{name: "help", args: []string{"--help"}, wantHelp: help},
	{name: "command help", args: []string{showCmdName, "--help"}, wantHelp: "Usage: changelog show [<version>] [flags]"},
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
			var dirs []string
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr, fakeTags(tt.tags, tt.tagsErr, &dirs))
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
			if strings.Join(dirs, ",") != strings.Join(tt.wantDirs, ",") {
				t.Errorf("git ran in %q, want %q", dirs, tt.wantDirs)
			}
		})
	}
}

func TestGitTags(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "first"},
		{gitTag, firstTag},
		{gitTag, "yeslint/v0.1.0"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "second"},
		{gitTag, "v2.0.0"},
		{"reset", "-q", "--hard", "HEAD~1"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	got, err := gitTags(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "v1.0.0,yeslint/v0.1.0" {
		t.Fatalf("tags = %q", got)
	}
	if _, err := gitTags(filepath.Join(dir, "missing")); err == nil || !strings.HasPrefix(err.Error(), "git tag --merged HEAD:") {
		t.Fatalf("err = %v, want one for git tag --merged HEAD", err)
	}
}
