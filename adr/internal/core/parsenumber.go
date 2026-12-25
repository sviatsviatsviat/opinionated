package core

import (
	"fmt"
	"regexp"
)

var numberText = regexp.MustCompile(`^(?:ADR-)?(\d{1,4})$`)

// ParseNumber reads the number of a record written as 2, 0002 or ADR-0002.
func ParseNumber(text string) (int, error) {
	match := numberText.FindStringSubmatch(text)
	if match == nil || numberOf(match[1]) == 0 {
		return 0, fmt.Errorf("%q is not the number of a record: write it as 2, 0002 or ADR-0002", text)
	}
	return numberOf(match[1]), nil
}
