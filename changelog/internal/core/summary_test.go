package core

import (
	"fmt"
	"strings"
	"testing"
)

const summaryOfA = "added 1: a"

func addedEntry(text string) string {
	return fmt.Sprintf("## [Unreleased]\n\n### Added\n\n- %s\n", text)
}

func TestSummary(t *testing.T) {
	long := strings.Repeat("word ", 20) + "end"
	cut := strings.TrimSpace(long[:72]) + "…"
	exact, accents := strings.Repeat("x", 72), strings.Repeat("é", 72)+"…"
	tests := []struct{ name, source, kind, want string }{
		{name: "a short entry", source: oneAddedFile, kind: kindAdded, want: summaryOfA},
		{name: "the kind ignores case", source: oneAddedFile, kind: "Added", want: summaryOfA},
		{name: "a continuation line joins the first", source: "## [Unreleased]\n\n### Fixed\n\n- a\n  b   c\n", kind: kindFixed, want: "fixed 1: a b c"},
		{name: "a long entry is cut at 72 characters", source: addedEntry(long), kind: kindAdded, want: "added 1: " + cut},
		{name: "an entry of exactly 72 characters is kept", source: addedEntry(exact), kind: kindAdded, want: "added 1: " + exact},
		{name: "the cut keeps whole characters", source: addedEntry(strings.Repeat("é", 80)), kind: kindAdded, want: "added 1: " + accents},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Summary([]byte(tt.source), tt.kind, 1); err != nil || got != tt.want {
				t.Errorf("Summary = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
	if _, err := Summary([]byte(oneAddedFile), kindAdded, 2); err == nil || err.Error() != "no entry 2 under Added in Unreleased, it has 1" {
		t.Errorf("Summary of entry 2 error = %v", err)
	}
}

func TestWritten(t *testing.T) {
	long := strings.Repeat("x", 401)
	line, warning, err := Written([]byte(addedEntry(long)), kindAdded, 1)
	if err != nil || !strings.HasPrefix(line, "added 1: xxx") || !strings.HasPrefix(warning, "changelog: warning: added 1 has 401 characters") {
		t.Errorf("Written of a long entry = %q, %q, %v", line, warning, err)
	}
	if line, warning, err = Written([]byte(oneAddedFile), kindAdded, 1); err != nil || line != summaryOfA || warning != "" {
		t.Errorf("Written of a short entry = %q, %q, %v", line, warning, err)
	}
	if _, _, err = Written([]byte(oneAddedFile), kindAdded, 2); err == nil {
		t.Error("Written of entry 2 has no error")
	}
}
