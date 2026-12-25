package core

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

// Add appends entry as the last of kind under Unreleased, creating the kind in the canonical order and the section when missing, and returns the new entry's hash.
func Add(source []byte, kind, entry string) ([]byte, string, error) {
	name, rank, err := canonicalKind(kind)
	if err != nil {
		return nil, "", err
	}
	if entry, err = checkEntry(entry); err != nil {
		return nil, "", err
	}
	changelog := Parse(source)
	nl := newline(source)
	block := fmt.Sprintf("### %[1]s%[2]s%[2]s- %[3]s", name, nl, entry)
	want := outline(source, -1)
	section, ok := changelog.Find("unreleased")
	if !ok {
		return verified(addSection(source, changelog, fmt.Sprintf("## [Unreleased]%[1]s%[1]s%[2]s", nl, block), nl), slices.Insert(want, 0, "[Unreleased]|"), name, entry)
	}
	if existing, err := alreadyThere(source, section, name, entry); existing || err != nil {
		return nil, "", err
	}
	if i := slices.IndexFunc(section.Kinds, func(k Kind) bool { return strings.EqualFold(k.Name, name) }); i >= 0 {
		return verified(addEntry(source, section.Kinds[i], entry, nl), want, name, entry)
	}
	later := func(k Kind) bool {
		_, r, err := canonicalKind(k.Name)
		return err == nil && r > rank
	}
	if i := slices.IndexFunc(section.Kinds, later); i >= 0 {
		return verified(splice(source, section.Kinds[i].start, section.Kinds[i].start, fmt.Sprintf("%[2]s%[1]s%[1]s", nl, block), nl, 0), want, name, entry)
	}
	return verified(splice(source, section.end, section.end, fmt.Sprintf("%[1]s%[1]s%[2]s", nl, block), nl, 0), want, name, entry)
}

func alreadyThere(source []byte, section Section, name, entry string) (bool, error) {
	// Another kind or text with the same hash is a collision, which verified reports.
	for _, k := range section.Kinds {
		for _, e := range k.Entries {
			if strings.EqualFold(k.Name, name) && collapse(e.Text(source)) == collapse(entry) {
				return true, fmt.Errorf("the entry is already there as %s", summaryOf(source, k, e))
			}
		}
	}
	return false, nil
}

func addEntry(source []byte, kind Kind, entry, nl string) []byte {
	if len(kind.Entries) == 0 {
		return splice(source, kind.end, kind.end, fmt.Sprintf("%[1]s%[1]s- %[2]s", nl, entry), nl, '-')
	}
	last := kind.Entries[len(kind.Entries)-1]
	gap := nl
	if n := len(kind.Entries); n > 1 {
		previous := kind.Entries[n-2]
		between := source[previous.End:last.Offset]
		sameList := source[previous.Offset] == source[last.Offset] && len(bytes.TrimSpace(between)) == 0
		if sameList && bytes.Count(between, []byte("\n")) > 1 {
			gap = fmt.Sprintf("%[1]s%[1]s", nl)
		}
	}
	indent := source[lineStart(source, last.Offset):last.Offset]
	return splice(source, last.End, last.End, fmt.Sprintf("%s%s%c %s", gap, indent, source[last.Offset], entry), nl, source[last.Offset])
}

func addSection(source []byte, changelog *Changelog, section, nl string) []byte {
	switch {
	case len(changelog.Sections) > 0:
		return splice(source, changelog.Sections[0].headStart, changelog.Sections[0].headStart, fmt.Sprintf("%[2]s%[1]s%[1]s", nl, section), nl, 0)
	case changelog.end == 0:
		return splice(source, 0, 0, fmt.Sprintf("%s%s", section, nl), nl, 0)
	}
	return splice(source, changelog.end, changelog.end, fmt.Sprintf("%[1]s%[1]s%[2]s", nl, section), nl, 0)
}
