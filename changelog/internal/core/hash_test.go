package core

import (
	"fmt"
	"strings"
	"testing"
)

const spellsFixed = "t6236379"

func TestEntryHash_isStable(t *testing.T) {
	// The hash is never stored, so these are the values a later version must still calculate.
	tests := []struct{ kind, text, want string }{
		{kindFixed, "First.", "ubefg"},
		{kindFixed, "Second.", "pngof"},
		{kindFixed, "Third.", "lzhbh"},
		{kindAdded, "a", "zsnct"},
		{kindFixed, "a", "nknzf"},
	}
	for _, tt := range tests {
		if got := entryHash(tt.kind, tt.text); got != tt.want {
			t.Errorf("entryHash(%q, %q) = %q, want %q", tt.kind, tt.text, got, tt.want)
		}
	}
}

func TestEntryHash_isOfTheContent(t *testing.T) {
	base := entryHash("Fixed", "one two")
	same := []struct{ name, kind, text string }{
		{"the kind in another case", "FIXED", "one two"},
		{"runs of spaces", kindFixed, "one   two"},
		{"a line break and indentation", kindFixed, "one\n  two"},
		{"a line break in CRLF", kindFixed, "one\r\n  two"},
		{"a tab and surrounding space", kindFixed, "\tone\ttwo  "},
	}
	for _, tt := range same {
		if got := entryHash(tt.kind, tt.text); got != base {
			t.Errorf("%s: hash = %q, want %q", tt.name, got, base)
		}
	}
	different := []struct{ name, kind, text string }{
		{"another kind", kindAdded, "one two"},
		{"another case", kindFixed, "One two"},
		{"another word", kindFixed, "one three"},
		{"no space", kindFixed, "onetwo"},
	}
	for _, tt := range different {
		if got := entryHash(tt.kind, tt.text); got == base {
			t.Errorf("%s: hash is also %q", tt.name, got)
		}
	}
}

func TestEntryHash_isShortLetters(t *testing.T) {
	for i := range 2000 {
		hash := entryHash(kindAdded, fmt.Sprintf("entry %d", i))
		if !validHash(hash) {
			t.Fatalf("hash %q of entry %d is not %d lowercase letters", hash, i, hashLength)
		}
	}
}

// The hashes spread over all 26^5 of them: 5,000 texts have 12.5 million pairs, and about one of them is expected to share a hash by chance.
func TestEntryHash_spread(t *testing.T) {
	seen := map[string]int{}
	const texts = 5000
	for i := range texts {
		seen[entryHash("changed", strings.Repeat("word ", i%7)+fmt.Sprint(i))]++
	}
	pairs := 0
	for _, n := range seen {
		pairs += n * (n - 1) / 2
	}
	if pairs > 10 {
		t.Errorf("%d texts have %d pairs with the same hash, want about 1", texts, pairs)
	}
}

func TestParse_hashes(t *testing.T) {
	section, _ := Parse([]byte("## [Unreleased]\n\n### Added\n\n- one  two\n  three\n* b\n\n### Fixed\n\n- b\n")).Find("unreleased")
	got := []string{section.Kinds[0].Entries[0].Hash, section.Kinds[0].Entries[1].Hash, section.Kinds[1].Entries[0].Hash}
	want := []string{entryHash(kindAdded, "one two three"), entryHash(kindAdded, "b"), entryHash(kindFixed, "b")}
	if fmt.Sprint(got) != fmt.Sprint(want) || got[1] == got[2] {
		t.Errorf("hashes = %v, want %v, and the same text under two kinds has two", got, want)
	}
}

func TestLegacyReference(t *testing.T) {
	const legacy = "entries are named by the 5-letter hash that show prints before an entry, not by kind and number: run show, then edit <hash> <entry> or remove <hash>"
	spelled := fmt.Sprintf("## [Unreleased]\n\n### Fixed\n\n- %s\n", spellsFixed)
	tests := []struct{ name, source, ref, next, want string }{
		{name: "a hash", source: oneAddedFile, ref: "kbtqs"},
		{name: "a kind and text", source: oneAddedFile, ref: kindFixed, next: "text"},
		{name: "a kind and a number", source: oneAddedFile, ref: "added", next: "2", want: legacy},
		{name: "a kind in capitals and a number", source: oneAddedFile, ref: "Fixed", next: "10", want: legacy},
		{name: "a kind and a number, with no file", ref: "removed", next: "1", want: legacy},
		{name: "a number", source: oneAddedFile, ref: "2"},
		{name: "an entry has the hash that spells the kind", source: spelled, ref: kindFixed, next: "2026"},
		{name: "another entry has it, so the kind is the old form", source: oneAddedFile, ref: kindFixed, next: "2026", want: legacy},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := LegacyReference([]byte(tt.source), tt.ref, tt.next)
			if got := fmt.Sprint(err); (err == nil) != (tt.want == "") || (err != nil && got != tt.want) {
				t.Errorf("LegacyReference(%q, %q) = %v, want %q", tt.ref, tt.next, err, tt.want)
			}
		})
	}
	if hash := entryHash(kindFixed, spellsFixed); hash != "fixed" {
		t.Fatalf("the hash of %q is %q, want it to spell the kind", spellsFixed, hash)
	}
}
