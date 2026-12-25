package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	checkCmd   = "check"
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
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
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
