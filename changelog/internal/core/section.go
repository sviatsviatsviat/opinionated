package core

import (
	"bytes"
	"errors"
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

var errNoEntry = errors.New("no entry")

// Entry returns the one entry of the section that has the hash, with its kind. It is an error when none or more than one has it.
func (s Section) Entry(hash string) (Kind, Entry, error) {
	if !validHash(hash) {
		return Kind{}, Entry{}, badHash(hash)
	}
	var kinds []Kind
	var entries []Entry
	for _, k := range s.Kinds {
		for _, e := range k.Entries {
			if e.Hash == hash {
				kinds, entries = append(kinds, k), append(entries, e)
			}
		}
	}
	switch len(entries) {
	case 0:
		return Kind{}, Entry{}, fmt.Errorf("%w %s in %s; the hash of an entry changes when it is edited and a removed entry has none, so take the current one from show or search", errNoEntry, hash, s.Label)
	case 1:
		return kinds[0], entries[0], nil
	}
	lines := make([]string, len(entries))
	for i, e := range entries {
		lines[i] = fmt.Sprint(e.Line)
	}
	return Kind{}, Entry{}, fmt.Errorf("%d entries in %s have the hash %s, on lines %s: entries of the same kind and text cannot be told apart, and neither can the rare entries whose hashes collide, so change one of them in the file by hand", len(entries), s.Label, hash, strings.Join(lines, ", "))
}

// Raw returns the body as written, trimmed, with one final newline, or "" when it is empty.
func (s Section) Raw(source []byte) string {
	text, _ := s.body(source)
	if len(text) == 0 {
		return ""
	}
	return fmt.Sprintf("%s\n", text)
}

// Labeled returns the Raw body with each entry's list marker replaced by its hash and a colon, "kbtqs:".
func (s Section) Labeled(source []byte) string {
	text, offset := s.body(source)
	if len(text) == 0 {
		return ""
	}
	var out strings.Builder
	last := 0
	for _, kind := range s.Kinds {
		for _, e := range kind.Entries {
			out.Write(text[last : e.Offset-offset])
			fmt.Fprintf(&out, "%s:", e.Hash)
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

func badHash(ref string) error {
	return fmt.Errorf("%q is not an entry hash: entries are named by the %d lowercase letters that show, search, add and edit print before an entry, not by number", ref, hashLength)
}
