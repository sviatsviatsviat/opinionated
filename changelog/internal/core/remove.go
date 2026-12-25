package core

import (
	"bytes"
	"fmt"
	"slices"
)

// Remove deletes the entry with the hash under Unreleased, and the kind's heading with its last entry when nothing else is under it.
func Remove(source []byte, hash string) ([]byte, error) {
	k, e, err := unreleasedEntry(source, hash)
	if err != nil {
		return nil, err
	}
	// The blank lines before the entry go with it when it ends the kind, and those after it otherwise.
	nl := newline(source)
	from, to := trimmedEnd(source, e.Offset), e.End
	switch {
	case to < k.end:
		blank := len(source[to:]) - len(bytes.TrimLeft(source[to:], " \t\r\n"))
		from, to = lineStart(source, e.Offset), lineStart(source, to+blank)
	case from == k.headEnd:
		from = trimmedEnd(source, k.start)
	}
	removed := splice(source, from, to, "", nl, source[e.Offset])
	if !slices.Equal(outline(removed, -1), outline(source, e.Offset)) {
		return nil, fmt.Errorf("removing entry %s under %s would change other entries, as indented content below it would join the entry above", hash, k.Name)
	}
	return removed, nil
}
