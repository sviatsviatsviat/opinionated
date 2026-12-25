package core

import (
	"slices"
	"testing"
)

func TestSectionNames(t *testing.T) {
	want := []SectionName{"context", "options", "outcome", "consequences", "arguments"}
	if got := SectionNames(); !slices.Equal(got, want) {
		t.Fatalf("SectionNames = %q, want %q", got, want)
	}
}
