package core

import (
	"fmt"
	"strings"
)

const summaryRunes = 72

// Summary returns the entry with the hash under Unreleased as one line, "added kbtqs: text", with the text on one line and cut to 72 characters with "…" when longer.
func Summary(source []byte, hash string) (string, error) {
	k, e, err := unreleasedEntry(source, hash)
	if err != nil {
		return "", err
	}
	return summaryOf(source, k, e), nil
}

func summaryOf(source []byte, k Kind, e Entry) string {
	text := []rune(collapse(e.Text(source)))
	if len(text) > summaryRunes {
		return fmt.Sprintf("%s %s: %s…", strings.ToLower(k.Name), e.Hash, strings.TrimSpace(string(text[:summaryRunes])))
	}
	return fmt.Sprintf("%s %s: %s", strings.ToLower(k.Name), e.Hash, string(text))
}

// Written returns the Summary of the entry with the hash under Unreleased, and a warning line, "changelog: warning: ...", when its text is longer than 400 characters, and "" otherwise.
func Written(source []byte, hash string) (line, warning string, err error) {
	if line, err = Summary(source, hash); err != nil {
		return "", "", err
	}
	warning, err = longEntryWarning(source, hash)
	return line, warning, err
}
