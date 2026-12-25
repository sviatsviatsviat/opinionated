package core

import (
	"bytes"
	"fmt"
	"strings"
)

// View says what of a record Show prints: the sections, all of it, or the
// decision when both are empty.
type View struct {
	Sections []SectionName
	Full     bool
}

func showRecord(r *Record, supersededBy []int, view View) (string, error) {
	if view.Full {
		return fullRecord(r, supersededBy), nil
	}
	var parts []string
	switch {
	case len(view.Sections) > 0:
		parts = append(parts, supersededLine(supersededBy))
		for _, name := range view.Sections {
			text, ok := sectionText(r, name)
			if !ok {
				return "", fmt.Errorf("%s has no %s section", r.Name, name)
			}
			parts = append(parts, text)
		}
	default:
		outcome, ok := sectionNamed(r, outcomeName)
		if !ok {
			return "", fmt.Errorf("%s has no %s section", r.Name, outcomeName)
		}
		end := outcome.End
		if consequences, ok := sectionNamed(r, consequencesName); ok {
			end = consequences.End
		}
		if r.Title != "" {
			parts = append(parts, string(r.source[r.titleStart:r.titleEnd]))
		}
		parts = append(parts, supersededLine(supersededBy), string(r.source[outcome.Start:end]))
	}
	eol := lineEnding(r)
	return joinParts(parts, eol+eol) + eol, nil
}

func supersededLine(by []int) string {
	if len(by) == 0 {
		return ""
	}
	return fmt.Sprintf("superseded by %s", Numbers(by))
}

func joinParts(parts []string, separator string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, separator)
}

func sectionText(r *Record, name SectionName) (string, bool) {
	s, ok := sectionNamed(r, name)
	if !ok {
		return "", false
	}
	return string(r.source[s.Start:s.End]), true
}

func fullRecord(r *Record, supersededBy []int) string {
	line := supersededLine(supersededBy)
	if line == "" {
		return string(r.source)
	}
	// The line takes the line ending of the file, and is the first line when the record has no title.
	eol := lineEnding(r)
	if r.Title == "" {
		return fmt.Sprintf("%s%s%s", line, eol+eol, r.source)
	}
	return fmt.Sprintf("%s%s%s%s", r.source[:r.titleEnd], eol+eol, line, r.source[r.titleEnd:])
}

func lineEnding(r *Record) string {
	if bytes.Contains(r.source, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}
