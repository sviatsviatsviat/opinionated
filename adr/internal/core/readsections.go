package core

import "slices"

var consequencesSection = sectionDef{consequencesName, "Consequences", 3}

func readSections(r *Record, headings []heading) {
	// Of a name that repeats, the first heading counts.
	for _, def := range requiredSections {
		if i := slices.IndexFunc(headings, func(h heading) bool { return h.raw == "## "+def.heading }); i >= 0 {
			r.Sections = append(r.Sections, sectionAt(r, def, headings, i))
		}
	}
	readConsequences(r, headings)
	slices.SortFunc(r.Sections, func(a, b Section) int { return a.Start - b.Start })
}

func readConsequences(r *Record, headings []heading) {
	// The first ### Consequences inside the outcome is a section of its own, which the outcome stops before.
	outcome, ok := sectionNamed(r, outcomeName)
	if !ok {
		return
	}
	i := slices.IndexFunc(headings, func(h heading) bool {
		return h.raw == "### "+consequencesSection.heading && h.start > outcome.Start && h.start < outcome.End
	})
	if i < 0 {
		return
	}
	consequences := sectionAt(r, consequencesSection, headings, i)
	// It runs to the end of the outcome, so that every byte of the outcome is in one section.
	consequences.End = outcome.End
	r.Sections = append(r.Sections, consequences)
	for j := range r.Sections {
		if r.Sections[j].Name == outcomeName {
			r.Sections[j].End = trimmedEnd(r.source, consequences.Start)
		}
	}
}

func sectionAt(r *Record, def sectionDef, headings []heading, i int) Section {
	h := headings[i]
	end := len(r.source)
	for _, next := range headings[i+1:] {
		if next.level <= def.level {
			end = next.start
			break
		}
	}
	return Section{Name: def.name, Line: h.line, Start: h.start, End: trimmedEnd(r.source, end)}
}
