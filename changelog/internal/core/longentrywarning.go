package core

import (
	"fmt"
	"strings"
)

const longEntryRunes = 400

func longEntryWarning(source []byte, kind string, n int) (string, error) {
	k, e, err := unreleasedEntry(source, kind, n)
	if err != nil {
		return "", err
	}
	length := len([]rune(collapse(e.Text(source))))
	if length <= longEntryRunes {
		return "", nil
	}
	return fmt.Sprintf("changelog: warning: %s %d has %d characters, more than %d: a long entry is hard to read in release notes, so consider splitting it into entries that each say one change or one step the user must take\n", strings.ToLower(k.Name), n, length, longEntryRunes), nil
}
