package core

import "bytes"

// Entry is a top-level item of an unordered list below a kind. Hash names it for edit and remove. Offset is its marker, End the offset after its last byte.
type Entry struct {
	Hash   string
	Line   int
	Offset int
	End    int
}

// Text returns what follows the marker, continuation lines included, trimmed.
func (e Entry) Text(source []byte) string {
	return string(bytes.TrimSpace(source[e.Offset+1 : e.End]))
}
