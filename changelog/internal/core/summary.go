package core

import (
	"fmt"
	"strings"
)

const summaryRunes = 72

// Summary returns entry n of kind under Unreleased as one line, "added 3: text", with the text on one line and cut to 72 characters with "…" when longer.
func Summary(source []byte, kind string, n int) (string, error) {
	k, e, err := unreleasedEntry(source, kind, n)
	if err != nil {
		return "", err
	}
	text := []rune(collapse(e.Text(source)))
	if len(text) > summaryRunes {
		return fmt.Sprintf("%s %d: %s…", strings.ToLower(k.Name), n, strings.TrimSpace(string(text[:summaryRunes]))), nil
	}
	return fmt.Sprintf("%s %d: %s", strings.ToLower(k.Name), n, string(text)), nil
}

// Written returns the Summary of entry n of kind under Unreleased, and a warning line, "changelog: warning: ...", when its text is longer than 400 characters, and "" otherwise.
func Written(source []byte, kind string, n int) (line, warning string, err error) {
	if line, err = Summary(source, kind, n); err != nil {
		return "", "", err
	}
	warning, err = longEntryWarning(source, kind, n)
	return line, warning, err
}
