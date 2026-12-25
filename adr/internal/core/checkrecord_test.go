package core

import (
	"slices"
	"testing"
)

func TestSourceReferences(t *testing.T) {
	text := "Node.js and x.js are technologies, but main.py is a file. `y.js` and [z](z.js) are not, nor is `src/a`.\n" +
		"```\nsrc/a\n```\n"
	want := []string{"y.js", "z.js", "src/a", mainPy}
	if got := texts(sourceReferences(text)); !slices.Equal(got, want) {
		t.Fatalf("sourceReferences = %q, want %q", got, want)
	}
}
