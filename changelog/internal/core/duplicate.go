package core

import "strings"

func repeated(source []byte, kind Kind, entry string) int {
	// Line breaks of a continuation and runs of spaces are not part of what makes an entry the same.
	want := collapse(entry)
	for _, e := range kind.Entries {
		if collapse(e.Text(source)) == want {
			return e.Number
		}
	}
	return 0
}

func collapse(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
