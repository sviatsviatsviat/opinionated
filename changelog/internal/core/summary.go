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
	text := []rune(strings.Join(strings.Fields(e.Text(source)), " "))
	if len(text) > summaryRunes {
		return fmt.Sprintf("%s %d: %s…", strings.ToLower(k.Name), n, strings.TrimSpace(string(text[:summaryRunes]))), nil
	}
	return fmt.Sprintf("%s %d: %s", strings.ToLower(k.Name), n, string(text)), nil
}
