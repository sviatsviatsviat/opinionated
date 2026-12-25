package core

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	unfilledItem = "…"
)

var (
	chosen      = regexp.MustCompile(`Chosen option: "(.+?)", because \S`)
	placeholder = regexp.MustCompile(`\{[^{}]*\}`)
	adrNumber   = regexp.MustCompile(`\bADR[- ](\d{4})\b`)
)

func checkRecord(r *Record, numbers map[int]string) []Finding {
	// numbers holds the file of each record that exists, by number.
	var findings []Finding
	findings = append(findings, checkSourceReferences(r)...)
	findings = append(findings, checkSections(r)...)
	findings = append(findings, checkOptions(r)...)
	findings = append(findings, checkOutcome(r)...)
	findings = append(findings, checkPlaceholders(r)...)
	findings = append(findings, checkReferences(r, numbers)...)
	return findings
}

func findingAt(r *Record, line int, format string, args ...any) Finding {
	return Finding{Name: r.Name, Line: line, Message: fmt.Sprintf(format, args...)}
}

func quote(text string) string {
	return fmt.Sprintf(`"%s"`, text)
}

func checkSections(r *Record) []Finding {
	var findings []Finding
	if r.Title == "" {
		findings = append(findings, findingAt(r, 1, "must start with a # title"))
	}
	previous, previousAt := "", -1
	for _, def := range requiredSections {
		heading := fmt.Sprintf("## %s", def.heading)
		section, ok := sectionNamed(r, def.name)
		switch {
		case !ok:
			findings = append(findings, findingAt(r, 1, "missing %s", quote(heading)))
		case previous != "" && section.Start < previousAt:
			findings = append(findings, findingAt(r, section.Line, "%s must come after %s", quote(heading), quote(previous)))
		default:
			previous, previousAt = heading, section.Start
		}
	}
	return findings
}

func checkOutcome(r *Record) []Finding {
	section, ok := sectionNamed(r, outcomeName)
	if !ok {
		return nil
	}
	match := chosen.FindStringSubmatch(collapsed(string(r.noHTML[section.Start:section.End])))
	if match == nil {
		return []Finding{findingAt(r, section.Line, `Decision Outcome must say Chosen option: "<option>", because <why>`)}
	}
	if options, ok := sectionNamed(r, optionsName); ok {
		for _, i := range itemsIn(r, options) {
			if i.text == match[1] {
				return nil
			}
		}
	}
	return []Finding{findingAt(r, section.Line, "chosen option %s is not one of the considered options", quote(match[1]))}
}

func checkPlaceholders(r *Record) []Finding {
	var findings []Finding
	if at := placeholder.FindIndex(r.noCode); at != nil {
		findings = append(findings, findingAt(r, lineOf(r, at[0]), "has an unfilled placeholder %s", r.noCode[at[0]:at[1]]))
	}
	if i := slices.IndexFunc(r.items, func(it item) bool { return strings.HasPrefix(it.text, unfilledItem) }); i >= 0 {
		findings = append(findings, findingAt(r, r.items[i].line, `has an unfilled "…" list item`))
	}
	return findings
}

func checkReferences(r *Record, numbers map[int]string) []Finding {
	var findings []Finding
	for _, m := range adrNumber.FindAllSubmatchIndex(r.noCode, -1) {
		digits := string(r.noCode[m[2]:m[3]])
		if _, ok := numbers[numberOf(digits)]; !ok {
			findings = append(findings, findingAt(r, lineOf(r, m[0]), "refers to ADR %s, which does not exist", digits))
		}
	}
	for _, s := range r.Supersedes {
		if s.Number >= r.Number {
			findings = append(findings, findingAt(r, s.Line, "supersedes ADR-%04d, which is not older than this record", s.Number))
		}
	}
	return findings
}

func checkSourceReferences(r *Record) []Finding {
	var findings []Finding
	for _, reference := range sourceReferences(string(r.noHTML)) {
		findings = append(findings, findingAt(r, lineOf(r, reference.at), "refers to source code: %s", reference.text))
	}
	return findings
}

var marked = regexp.MustCompile("(?s)```.*?```|`[^`\\n]*`|\\]\\([^)]*\\)")

var technologyName = regexp.MustCompile(`^[\w-]+\.js$`)

func sourceReferences(text string) []located {
	var found []located
	for _, span := range marked.FindAllStringIndex(text, -1) {
		for _, reference := range referencesIn(text[span[0]:span[1]]) {
			found = append(found, located{reference.text, span[0] + reference.at})
		}
	}
	// The marked parts become spaces of the same length, so that offsets stay.
	rest := marked.ReplaceAllStringFunc(text, func(part string) string { return strings.Repeat(" ", len(part)) })
	for _, reference := range referencesIn(rest) {
		if !technologyName.MatchString(reference.text) {
			found = append(found, reference)
		}
	}
	var distinct []located
	for _, reference := range found {
		if !slices.ContainsFunc(distinct, func(d located) bool { return d.text == reference.text }) {
			distinct = append(distinct, reference)
		}
	}
	return distinct
}

type located struct {
	text string
	at   int
}
