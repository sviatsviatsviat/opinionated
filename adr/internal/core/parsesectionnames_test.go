package core

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestParseSectionNames(t *testing.T) {
	got, err := ParseSectionNames("outcome, consequences,outcome")
	if err != nil || !slices.Equal(got, []SectionName{outcomeName, consequencesName, outcomeName}) {
		t.Fatalf("ParseSectionNames = %q, %v", got, err)
	}
	for _, bad := range []string{"", "Outcome", "decision", "pros"} {
		_, err := ParseSectionNames(fmt.Sprintf("context,%s", bad))
		if err == nil || !strings.Contains(err.Error(), "use context, options, outcome, consequences or arguments") {
			t.Errorf("ParseSectionNames(%q) error = %v", bad, err)
		}
	}
}
