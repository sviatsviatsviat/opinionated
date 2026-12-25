package core

import (
	"fmt"
	"strings"
)

// Edit replaces the text of entry n of kind under Unreleased, with its continuation lines and nested content, and keeps its marker.
func Edit(source []byte, kind string, n int, entry string) ([]byte, error) {
	k, e, err := unreleasedEntry(source, kind, n)
	if err != nil {
		return nil, err
	}
	if entry, err = checkEntry(entry); err != nil {
		return nil, err
	}
	return verified(splice(source, e.Offset+1, e.End, fmt.Sprintf(" %s", entry), newline(source), source[e.Offset]), outline(source, e.Offset), k.Name, n, entry)
}

// Replace replaces the one occurrence of old in the text of entry n of kind under Unreleased with with, and applies the rules of Edit to the result.
func Replace(source []byte, kind string, n int, old, with string) ([]byte, error) {
	k, e, err := unreleasedEntry(source, kind, n)
	if err != nil {
		return nil, err
	}
	if old == "" {
		return nil, fmt.Errorf("the text to replace is empty")
	}
	text := e.Text(source)
	if found := strings.Count(text, old); found != 1 {
		return nil, fmt.Errorf("the text to replace %q was found %d times in entry %d under %s, want exactly once; the entry is: %s", old, found, n, k.Name, text)
	}
	return Edit(source, kind, n, strings.Replace(text, old, with, 1))
}
