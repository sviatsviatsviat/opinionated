package core

import "bytes"

// Entry is a top-level item of an unordered list below a kind. Number counts through all its lists, Offset is its marker, End the offset after its last byte.
type Entry struct {
	Number int
	Offset int
	End    int
}

// Text returns what follows the marker, continuation lines included, trimmed.
func (e Entry) Text(source []byte) string {
	return string(bytes.TrimSpace(source[e.Offset+1 : e.End]))
}
