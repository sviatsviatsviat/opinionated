package core

import (
	"fmt"
	"strings"
	"testing"
)

var summaryOfA = fmt.Sprintf("added %s: a", entryHash(kindAdded, "a"))

func addedEntry(text string) string {
	return fmt.Sprintf("## [Unreleased]\n\n### Added\n\n- %s\n", text)
}

func TestSummary(t *testing.T) {
	long := strings.Repeat("word ", 20) + "end"
	cut := strings.TrimSpace(long[:72]) + "…"
	exact, accents := strings.Repeat("x", 72), strings.Repeat("é", 72)+"…"
	line := func(kind, text, shown string) string {
		return fmt.Sprintf("%s %s: %s", kind, entryHash(kind, text), shown)
	}
	tests := []struct{ name, source, kind, text, want string }{
		{name: "a short entry", source: oneAddedFile, kind: kindAdded, text: "a", want: summaryOfA},
		{name: "the heading may differ in case", source: "## [Unreleased]\n\n### added\n\n- a\n", kind: kindAdded, text: "a", want: summaryOfA},
		{name: "a continuation line joins the first", source: "## [Unreleased]\n\n### Fixed\n\n- a\n  b   c\n", kind: kindFixed, text: "a b c", want: line(kindFixed, "a b c", "a b c")},
		{name: "a long entry is cut at 72 characters", source: addedEntry(long), kind: kindAdded, text: long, want: line(kindAdded, long, cut)},
		{name: "an entry of exactly 72 characters is kept", source: addedEntry(exact), kind: kindAdded, text: exact, want: line(kindAdded, exact, exact)},
		{name: "the cut keeps whole characters", source: addedEntry(strings.Repeat("é", 80)), kind: kindAdded, text: strings.Repeat("é", 80), want: line(kindAdded, strings.Repeat("é", 80), accents)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Summary([]byte(tt.source), entryHash(tt.kind, tt.text)); err != nil || got != tt.want {
				t.Errorf("Summary = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
	if _, err := Summary([]byte(oneAddedFile), entryHash(kindAdded, "b")); err == nil || !strings.HasPrefix(err.Error(), "no entry") {
		t.Errorf("Summary of an unknown entry error = %v", err)
	}
}

func TestWritten(t *testing.T) {
	long := strings.Repeat("x", 401)
	hash := entryHash(kindAdded, long)
	line, warning, err := Written([]byte(addedEntry(long)), hash)
	if err != nil || !strings.HasPrefix(line, fmt.Sprintf("added %s: xxx", hash)) || !strings.HasPrefix(warning, fmt.Sprintf("changelog: warning: added %s has 401 characters", hash)) {
		t.Errorf("Written of a long entry = %q, %q, %v", line, warning, err)
	}
	if line, warning, err = Written([]byte(oneAddedFile), entryHash(kindAdded, "a")); err != nil || line != summaryOfA || warning != "" {
		t.Errorf("Written of a short entry = %q, %q, %v", line, warning, err)
	}
	if _, _, err = Written([]byte(oneAddedFile), entryHash(kindAdded, "b")); err == nil {
		t.Error("Written of an unknown entry has no error")
	}
}
