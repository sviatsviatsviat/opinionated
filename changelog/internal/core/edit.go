package core

import "fmt"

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
