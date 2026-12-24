package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	clean         = "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- c\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	help          = "Usage: changelog <command> [flags]"
	changelogFile = "CHANGELOG.md"
	checkCmdName  = "check"
	showCmdName   = "show"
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
	{name: "check a file by path", args: []string{"--file", "docs/log.md", "check"}, files: map[string]string{"docs/log.md": "## [Unreleased]\n### Added\n### Added\n"}, wantCode: 1,
		wantOut: "docs/log.md:3: \"### Added\" appears twice in the section\n"},
	{name: "check a missing file", args: []string{checkCmdName}, wantCode: 1, wantErr: "changelog: error: open CHANGELOG.md:"},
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
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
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
