package core

import (
	"bytes"
	"strings"
)

func sectionNamed(r *Record, name SectionName) (Section, bool) {
	for _, s := range r.Sections {
		if s.Name == name {
			return s, true
		}
	}
	return Section{}, false
}

func itemsIn(r *Record, s Section) []item {
	var in []item
	for _, i := range r.items {
		if i.offset >= s.Start && i.offset < s.End {
			in = append(in, i)
		}
	}
	return in
}

func lineOf(r *Record, offset int) int {
	return bytes.Count(r.source[:offset], []byte("\n")) + 1
}

func collapsed(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
