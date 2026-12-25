package core

import (
	"fmt"
	"strings"
)

// Edit replaces the text of the entry with the hash under Unreleased, with its continuation lines and nested content, keeps its marker, and returns the entry's new hash.
func Edit(source []byte, hash, entry string) ([]byte, string, error) {
	k, e, err := unreleasedEntry(source, hash)
	if err != nil {
		return nil, "", err
	}
	if entry, err = checkEntry(entry); err != nil {
		return nil, "", err
	}
	return verified(splice(source, e.Offset+1, e.End, fmt.Sprintf(" %s", entry), newline(source), source[e.Offset]), outline(source, e.Offset), k.Name, entry)
}

// Replace replaces the one occurrence of old in the text of the entry with the hash under Unreleased with with, and applies the rules of Edit to the result.
func Replace(source []byte, hash, old, with string) ([]byte, string, error) {
	k, e, err := unreleasedEntry(source, hash)
	if err != nil {
		return nil, "", err
	}
	if old == "" {
		return nil, "", fmt.Errorf("the text to replace is empty")
	}
	text := e.Text(source)
	if found := strings.Count(text, old); found != 1 {
		return nil, "", fmt.Errorf("the text to replace %q was found %d times in entry %s under %s, want exactly once; the entry is: %s", old, found, hash, k.Name, text)
	}
	return Edit(source, hash, strings.Replace(text, old, with, 1))
}
