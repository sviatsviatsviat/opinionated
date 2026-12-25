// Package core parses a Keep a Changelog file into sections, kinds
// of change and entries, checks its format and edits it.
package core

import (
	"strings"
	"unicode"
)

// Changelog is the sections of a changelog, newest first as written.
type Changelog struct {
	Sections []Section
	end      int
	source   []byte
}

// Find returns the section of version, ignoring case and a leading v, such as "unreleased" or "v1.2.0".
func (c *Changelog) Find(version string) (Section, bool) {
	want := normalize(version)
	for _, s := range c.Sections {
		if normalize(s.Label) == want {
			return s, true
		}
	}
	return Section{}, false
}

func normalize(label string) string {
	label = strings.ToLower(label)
	if rest, ok := strings.CutPrefix(label, "v"); ok && rest != "" && unicode.IsDigit(rune(rest[0])) {
		return rest
	}
	return label
}
