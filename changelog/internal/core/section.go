package core

import (
	"bytes"
	"fmt"
	"strings"
)

// Section is an h2 heading and what follows it up to the next h1 or h2 or the end, less the link definitions that end it.
type Section struct {
	Label     string
	Title     string
	Line      int
	Kinds     []Kind
	headStart int
	start     int
	end       int

	hasEntries bool
}

// Only returns the part of the section under each heading of kind, ignoring case.
func (s Section) Only(kind string) []Section {
	var parts []Section
	for _, k := range s.Kinds {
		if strings.EqualFold(k.Name, kind) {
			parts = append(parts, Section{Kinds: []Kind{k}, start: k.start, end: k.end})
		}
	}
	return parts
}

// Entry returns entry n of the first heading of kind in the section, ignoring case, with that heading.
func (s Section) Entry(kind string, n int) (Kind, Entry, error) {
	name, _, err := canonicalKind(kind)
	if err != nil {
		return Kind{}, Entry{}, err
	}
	for _, k := range s.Kinds {
		if strings.EqualFold(k.Name, name) {
			if n < 1 || n > len(k.Entries) {
				return Kind{}, Entry{}, fmt.Errorf("no entry %d under %s in %s, it has %d", n, name, s.Label, len(k.Entries))
			}
			return k, k.Entries[n-1], nil
		}
	}
	return Kind{}, Entry{}, fmt.Errorf("no %s in %s", name, s.Label)
}

// Raw returns the body as written, trimmed, with one final newline, or "" when it is empty.
func (s Section) Raw(source []byte) string {
	text, _ := s.body(source)
	if len(text) == 0 {
		return ""
	}
	return fmt.Sprintf("%s\n", text)
}

// Numbered returns the Raw body with each entry's list marker replaced by its number, "1.", "2.".
func (s Section) Numbered(source []byte) string {
	text, offset := s.body(source)
	if len(text) == 0 {
		return ""
	}
	var out strings.Builder
	last := 0
	for _, kind := range s.Kinds {
		for _, e := range kind.Entries {
			out.Write(text[last : e.Offset-offset])
			fmt.Fprintf(&out, "%d.", e.Number)
			last = e.Offset - offset + 1
		}
	}
	out.Write(text[last:])
	out.WriteString("\n")
	return out.String()
}

func (s Section) body(source []byte) ([]byte, int) {
	raw := source[s.start:s.end]
	skip := 0
	for {
		eol := bytes.IndexByte(raw[skip:], '\n')
		if eol < 0 || len(bytes.TrimSpace(raw[skip:skip+eol])) > 0 {
			break
		}
		skip += eol + 1
	}
	return bytes.TrimRight(raw[skip:], " \t\r\n"), s.start + skip
}
