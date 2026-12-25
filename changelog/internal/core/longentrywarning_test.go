package core

import (
	"fmt"
	"strings"
	"testing"
)

func TestLongEntryWarning(t *testing.T) {
	limit := strings.Repeat("x", longEntryRunes)
	tests := []struct{ name, text, want string }{
		{name: "a short entry", text: "a"},
		{name: "an entry of exactly the limit", text: limit},
		{name: "one character more", text: limit + "x", want: fmt.Sprintf("changelog: warning: added %s has 401 characters, more than 400: a long entry is hard to read in release notes, so consider splitting it into entries that each say one change or one step the user must take\n", entryHash(kindAdded, limit+"x"))},
		{name: "characters, not bytes", text: strings.Repeat("é", longEntryRunes)},
		{name: "runs of spaces and continuation lines count once", text: fmt.Sprintf("%s\n     %s  %s", strings.Repeat("x", 200), "y", strings.Repeat("x", 197))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := longEntryWarning([]byte(addedEntry(tt.text)), entryHash(kindAdded, tt.text)); err != nil || got != tt.want {
				t.Errorf("longEntryWarning = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
	if _, err := longEntryWarning([]byte(oneAddedFile), entryHash(kindAdded, "b")); err == nil {
		t.Error("longEntryWarning of an unknown entry has no error")
	}
}
