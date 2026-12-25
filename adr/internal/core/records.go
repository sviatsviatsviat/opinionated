package core

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var fileName = regexp.MustCompile(`^(\d{4})-[a-z0-9]+(-[a-z0-9]+)*\.md$`)

// Records are the records of one directory, and what only the set knows: gaps
// and repeats in the numbers, and the files that are not records.
type Records struct {
	records  []*Record
	numbers  map[int]string
	findings []Finding
}

// ParseRecords reads the records among files. A file that is not regular or is
// not named NNNN-title-with-dashes.md is no record; Check reports it.
func ParseRecords(files []File) *Records {
	s := &Records{numbers: map[int]string{}}
	for _, f := range files {
		match := fileName.FindStringSubmatch(f.Name)
		if match == nil || !f.Regular {
			s.findings = append(s.findings, Finding{Name: f.Name, Message: "must be a file named NNNN-title-with-dashes.md"})
			continue
		}
		number := numberOf(match[1])
		if first, used := s.numbers[number]; used {
			s.findings = append(s.findings, Finding{Name: f.Name, Message: fmt.Sprintf("number %s is already used by %s", match[1], first)})
		} else {
			s.numbers[number] = f.Name
		}
		s.records = append(s.records, parseRecord(f.Name, number, f.Data))
	}
	return s
}

// Check reports every problem of the records, the directory first, then by
// file and line.
func (s *Records) Check() []Finding {
	findings := slices.Clone(s.findings)
	findings = append(findings, s.missingNumbers()...)
	for _, r := range s.records {
		findings = append(findings, checkRecord(r, s.numbers)...)
	}
	slices.SortStableFunc(findings, func(a, b Finding) int {
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return a.Line - b.Line
	})
	return findings
}

func (s *Records) missingNumbers() []Finding {
	var findings []Finding
	highest := 0
	for n := range s.numbers {
		highest = max(highest, n)
	}
	for n := 1; n < highest; n++ {
		if _, ok := s.numbers[n]; !ok {
			findings = append(findings, Finding{Message: fmt.Sprintf("number %04d is missing", n)})
		}
	}
	return findings
}
