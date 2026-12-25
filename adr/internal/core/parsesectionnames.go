package core

import (
	"fmt"
	"strings"
)

// ParseSectionNames reads names separated by commas, as show --section takes
// them, and refuses one that is unknown.
func ParseSectionNames(list string) ([]SectionName, error) {
	var parsed []SectionName
	for text := range strings.SplitSeq(list, ",") {
		name := SectionName(strings.TrimSpace(text))
		if !isSectionName(name) {
			return nil, fmt.Errorf("unknown section %q: use %s", text, joinedNames())
		}
		parsed = append(parsed, name)
	}
	return parsed, nil
}

func isSectionName(name SectionName) bool {
	for _, known := range SectionNames() {
		if known == name {
			return true
		}
	}
	return false
}

func joinedNames() string {
	names := SectionNames()
	words := make([]string, len(names))
	for i, name := range names {
		words[i] = string(name)
	}
	return fmt.Sprintf("%s or %s", strings.Join(words[:len(words)-1], ", "), words[len(words)-1])
}
