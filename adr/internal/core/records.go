package core

import (
	"errors"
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
	slices.SortStableFunc(s.records, func(a, b *Record) int {
		if a.Number != b.Number {
			return a.Number - b.Number
		}
		return strings.Compare(a.Name, b.Name)
	})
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

// All returns the records by number, and by file name when a number repeats.
func (s *Records) All() []*Record {
	return s.records
}

// Find returns the record with the number, and fails when none or several have it.
func (s *Records) Find(number int) (*Record, error) {
	var found []*Record
	for _, r := range s.records {
		if r.Number == number {
			found = append(found, r)
		}
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no record is numbered %04d", number)
	case 1:
		return found[0], nil
	}
	names := make([]string, len(found))
	for i, r := range found {
		names[i] = r.Name
	}
	return nil, fmt.Errorf("number %04d is used by %s", number, strings.Join(names, " and "))
}

// SupersededBy returns the numbers of the newer records whose Supersedes line
// names the record with that number, in ascending order.
func (s *Records) SupersededBy(number int) []int {
	var by []int
	for _, r := range s.records {
		named := slices.ContainsFunc(r.Supersedes, func(m Mention) bool { return m.Number == number })
		if named && r.Number > number && !slices.Contains(by, r.Number) {
			by = append(by, r.Number)
		}
	}
	return by
}

// Show returns the record with the number as view says, ending with a newline.
func (s *Records) Show(number int, view View) (string, error) {
	r, err := s.Find(number)
	if err != nil {
		return "", err
	}
	return showRecord(r, s.SupersededBy(number), view)
}

// New makes the next record from the template, numbered after the highest
// number, with the title and, when supersedes is not 0, a Supersedes line.
func (s *Records) New(template, title string, supersedes int) (File, error) {
	title = collapsed(title)
	slug := slugOf(title)
	if slug == "" {
		return File{}, fmt.Errorf("the title %q has no letter a-z or digit to name the file by", title)
	}
	if supersedes > 0 {
		if _, err := s.Find(supersedes); err != nil {
			return File{}, fmt.Errorf("cannot supersede ADR-%04d: %w", supersedes, err)
		}
	}
	next := 1
	for _, r := range s.records {
		next = max(next, r.Number+1)
	}
	if next > 9999 {
		return File{}, errors.New("all numbers up to 9999 are used")
	}
	return File{Name: fmt.Sprintf("%04d-%s.md", next, slug), Regular: true, Data: []byte(draft(template, title, supersedes))}, nil
}

func draft(template, title string, supersedes int) string {
	// The template starts with its title line; the rest is kept as it is.
	_, rest, _ := strings.Cut(template, "\n")
	var text strings.Builder
	fmt.Fprintf(&text, "# %s\n", title)
	if supersedes > 0 {
		fmt.Fprintf(&text, "\nSupersedes ADR-%04d\n", supersedes)
	}
	text.WriteString(rest)
	return text.String()
}

func slugOf(title string) string {
	// ASCII letters and digits in lower case, one dash for each other run of characters.
	var slug strings.Builder
	dash := false
	for _, c := range strings.ToLower(title) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			if dash && slug.Len() > 0 {
				slug.WriteByte('-')
			}
			slug.WriteRune(c)
			dash = false
		} else {
			dash = true
		}
	}
	return slug.String()
}
