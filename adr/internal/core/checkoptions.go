package core

import (
	"slices"
	"strings"
)

const prosAndCons = "## Pros and Cons of the Options"

func checkOptions(r *Record) []Finding {
	section, ok := sectionNamed(r, optionsName)
	if !ok {
		return nil
	}
	// A leftover "…" item is reported as unfilled, not counted as an option.
	var options []string
	for _, i := range itemsIn(r, section) {
		if !strings.HasPrefix(i.text, unfilledItem) {
			options = append(options, i.text)
		}
	}
	var findings []Finding
	if len(slices.Compact(slices.Sorted(slices.Values(options)))) < 2 {
		findings = append(findings, findingAt(r, section.Line, "must consider at least two options"))
	}
	if argued, ok := sectionNamed(r, argumentsName); ok {
		findings = append(findings, checkArguments(r, options, argued)...)
	}
	return findings
}

func checkArguments(r *Record, options []string, section Section) []Finding {
	var findings []Finding
	for _, option := range options {
		i := slices.IndexFunc(r.arguments, func(a argument) bool { return a.title == option })
		if i == -1 {
			findings = append(findings, findingAt(r, section.Line, "missing %s under %s", quote("### "+option), quote(prosAndCons)))
			continue
		}
		for _, side := range []string{"Good", "Bad"} {
			if !slices.ContainsFunc(r.arguments[i].items, func(it item) bool { return strings.HasPrefix(it.text, side+", because ") }) {
				findings = append(findings, findingAt(r, r.arguments[i].line, "option %s needs a %s argument", quote(option), quote(side+", because")))
			}
		}
	}
	for _, a := range r.arguments {
		if !slices.Contains(options, a.title) {
			findings = append(findings, findingAt(r, a.line, "%s is not one of the considered options", quote("### "+a.title)))
		}
	}
	return findings
}
