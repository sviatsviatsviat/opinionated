package core

import (
	"fmt"
	"strings"
	"testing"
)

func TestLongEntryWarning(t *testing.T) {
	limit := strings.Repeat("x", longEntryRunes)
	tests := []struct{ name, source, want string }{
		{name: "a short entry", source: oneAddedFile},
		{name: "an entry of exactly the limit", source: addedEntry(limit)},
		{name: "one character more", source: addedEntry(limit + "x"), want: "changelog: warning: added 1 has 401 characters, more than 400: a long entry is hard to read in release notes, so consider splitting it into entries that each say one change or one step the user must take\n"},
		{name: "characters, not bytes", source: addedEntry(strings.Repeat("é", longEntryRunes))},
		{name: "runs of spaces and continuation lines count once", source: addedEntry(fmt.Sprintf("%s\n     %s  %s", strings.Repeat("x", 200), "y", strings.Repeat("x", 197)))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := longEntryWarning([]byte(tt.source), kindAdded, 1); err != nil || got != tt.want {
				t.Errorf("longEntryWarning = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
	if _, err := longEntryWarning([]byte(oneAddedFile), kindAdded, 2); err == nil {
		t.Error("longEntryWarning of entry 2 has no error")
	}
}
