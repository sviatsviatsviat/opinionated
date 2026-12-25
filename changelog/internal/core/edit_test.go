package core

import (
	"fmt"
	"strings"
	"testing"
)

var editCases = []struct {
	name, source, kind string
	target             string
	entry, want        string
}{
	{name: "the text is replaced and the marker stays", source: "## [Unreleased]\n\n### Added\n\n* a\n* b\n\n### Fixed\n\n- f\n", kind: kindAdded, target: "b", entry: "B",
		want: "## [Unreleased]\n\n### Added\n\n* a\n* B\n\n### Fixed\n\n- f\n"},
	{name: "continuation lines and nested content go with the old text", source: "## [Unreleased]\n\n### Added\n\n- a\n  more\n  - nested\n\n  ```\n  x\n  ```\n- b\n", kind: kindAdded, target: "a more - nested ``` x ```", entry: "A",
		want: "## [Unreleased]\n\n### Added\n\n- A\n- b\n"},
	{name: "the last entry of a loose list", source: "## [Unreleased]\n\n### Added\n\n- a\n\n- b\n\n<!-- c -->\n", kind: kindAdded, target: "b", entry: "B",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n- B\n\n<!-- c -->\n"},
	{name: "an entry of the second list of a kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n* b\n", kind: kindAdded, target: "b", entry: "B",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n* B\n"},
	{name: "an empty bullet", source: "## [Unreleased]\n\n### Added\n\n-\n", kind: kindAdded, target: "", entry: "a",
		want: "## [Unreleased]\n\n### Added\n\n- a\n"},
	{name: "released sections are not addressed", source: "## [Unreleased]\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n", kind: kindFixed, target: "f", entry: "F",
		want: "## [Unreleased]\n\n### Fixed\n\n- F\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"},
	{name: "a definition directly below a fenced block does not join the new text", source: "## [Unreleased]\n\n### Added\n\n- a\n  ```\n  x\n  ```\n[x]: http://x\n", kind: kindAdded, target: "a ``` x ```", entry: "A",
		want: "## [Unreleased]\n\n### Added\n\n- A\n\n[x]: http://x\n"},
	{name: "CRLF and no final newline", source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- b", kind: kindAdded, target: "b", entry: "B",
		want: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- B"},
}

func TestEdit(t *testing.T) {
	for _, tt := range editCases {
		t.Run(tt.name, func(t *testing.T) {
			got, hash, err := Edit([]byte(tt.source), entryHash(tt.kind, tt.target), tt.entry)
			if err != nil || string(got) != tt.want || hash != entryHash(tt.kind, tt.entry) {
				t.Fatalf("Edit = %q, %q, %v, want %q and hash %q", got, hash, err, tt.want, entryHash(tt.kind, tt.entry))
			}
		})
	}
}

func TestEdit_errors(t *testing.T) {
	const released = "## [Unreleased]\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	const twins = "## [Unreleased]\n\n### Added\n\n- a\n- b\n- a\n"
	a, b, d := entryHash(kindAdded, "a"), entryHash(kindAdded, "b"), entryHash(kindAdded, "d")
	tests := []struct{ name, source, hash, entry, want string }{
		{name: "no such entry", source: oneAddedFile, hash: b, entry: "x", want: fmt.Sprintf("no entry %s in Unreleased; the hash of an entry changes when it is edited and a removed entry has none, so take the current one from show or search", b)},
		{name: "the kind makes the hash", source: oneAddedFile, hash: entryHash(kindFixed, "a"), entry: "x", want: fmt.Sprintf("no entry %s in Unreleased; the hash of an entry changes when it is edited and a removed entry has none, so take the current one from show or search", entryHash(kindFixed, "a"))},
		{name: "a released entry", source: released, hash: d, entry: "x", want: fmt.Sprintf("entry %s is in 1.0.0, and only Unreleased can be edited", d)},
		{name: "no Unreleased", source: "## [1.0.0] - 2026-01-02\n", hash: a, entry: "x", want: "there is no Unreleased section"},
		{name: aNumber, source: oneAddedFile, hash: "1", entry: "x", want: fmt.Sprintf(notHash, "1")},
		{name: "a hash of the wrong length", source: oneAddedFile, hash: a[:4], entry: "x", want: fmt.Sprintf(notHash, a[:4])},
		{name: "a hash in capitals", source: oneAddedFile, hash: strings.ToUpper(a), entry: "x", want: fmt.Sprintf(notHash, strings.ToUpper(a))},
		{name: "two entries with the hash", source: twins, hash: a, entry: "x", want: fmt.Sprintf("2 entries in Unreleased have the hash %s, on lines 5, 7: entries of the same kind and text cannot be told apart, and neither can the rare entries whose hashes collide, so change one of them in the file by hand", a)},
		{name: "a bad entry", source: oneAddedFile, hash: a, entry: "- x", want: markerError},
		{name: "a text that another entry has", source: twoEntries, hash: a, entry: "b", want: fmt.Sprintf("the entry %q would have the hash %s, as another entry of Unreleased does, so none of them could be named: it repeats that entry or, rarely, collides with it", "b", b)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _, err := Edit([]byte(tt.source), tt.hash, tt.entry); err == nil || err.Error() != tt.want {
				t.Fatalf("Edit = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}

const (
	oneLineError = "the entry must be one line"
	aNumber      = "a number"
	notHash      = "%q is not an entry hash: entries are named by the 5 lowercase letters that show, search, add and edit print before an entry, not by number"
	twoEntries   = "## [Unreleased]\n\n### Added\n\n- a\n- b\n"
)

func TestReplace(t *testing.T) {
	const source = "## [Unreleased]\n\n### Added\n\n* a `x` b\n* c\n\n### Fixed\n\n- f\n"
	tests := []struct{ name, old, with, want string }{
		{name: "a part is replaced and the marker stays", old: "`x`", with: "`y`", want: "## [Unreleased]\n\n### Added\n\n* a `y` b\n* c\n\n### Fixed\n\n- f\n"},
		{name: "an empty with deletes the text", old: " `x`", with: "", want: "## [Unreleased]\n\n### Added\n\n* a b\n* c\n\n### Fixed\n\n- f\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, hash, err := Replace([]byte(source), entryHash(kindAdded, "a `x` b"), tt.old, tt.with)
			if err != nil || string(got) != tt.want || hash == "" {
				t.Fatalf("Replace = %q, %q, %v, want %q", got, hash, err, tt.want)
			}
		})
	}
}

func TestReplace_errors(t *testing.T) {
	const source = "## [Unreleased]\n\n### Added\n\n- a b a\n- c\n  more\n"
	ab, c := entryHash(kindAdded, "a b a"), entryHash(kindAdded, "c more")
	tests := []struct{ name, hash, old, with, want string }{
		{name: "a missing text", hash: ab, old: "z", want: fmt.Sprintf(`the text to replace "z" was found 0 times in entry %s under Added, want exactly once; the entry is: a b a`, ab)},
		{name: "a text that occurs twice", hash: ab, old: "a", want: fmt.Sprintf(`the text to replace "a" was found 2 times in entry %s under Added, want exactly once; the entry is: a b a`, ab)},
		{name: "an empty text", hash: ab, old: "", want: "the text to replace is empty"},
		{name: "the whole entry deleted", hash: ab, old: "a b a", want: "the entry is empty"},
		{name: "a list marker", hash: ab, old: "a b", with: "- x", want: markerError},
		{name: "a line break", hash: ab, old: "b", with: "x\ny", want: oneLineError},
		{name: "a continuation line stays a second line", hash: c, old: "c", with: "d", want: oneLineError},
		{name: "a missing entry", hash: entryHash(kindAdded, "z"), old: "a", want: fmt.Sprintf("no entry %s in Unreleased; the hash of an entry changes when it is edited and a removed entry has none, so take the current one from show or search", entryHash(kindAdded, "z"))},
		{name: aNumber, hash: "1", old: "a", want: fmt.Sprintf(notHash, "1")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _, err := Replace([]byte(source), tt.hash, tt.old, tt.with); err == nil || err.Error() != tt.want {
				t.Fatalf("Replace = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}

// Issue #32: after the first of three entries is removed, a hash taken before names the entry meant, or nothing.
func TestStaleReference(t *testing.T) {
	source := []byte("## [Unreleased]\n")
	var hashes []string
	for _, text := range []string{"First.", "Second.", "Third."} {
		var hash string
		var err error
		if source, hash, err = Add(source, kindFixed, text); err != nil {
			t.Fatal(err)
		}
		hashes = append(hashes, hash)
	}
	first, second, third := hashes[0], hashes[1], hashes[2]
	source, err := Remove(source, first)
	if err != nil {
		t.Fatal(err)
	}
	const afterRemoval = "## [Unreleased]\n\n### Fixed\n\n- Second.\n- Third.\n"
	if string(source) != afterRemoval {
		t.Fatalf("file = %q, want %q", source, afterRemoval)
	}
	operations := []struct {
		name string
		run  func(hash string) ([]byte, error)
	}{
		{"edit", func(hash string) ([]byte, error) { got, _, err := Edit(source, hash, "Reworded."); return got, err }},
		{"edit --replace", func(hash string) ([]byte, error) { got, _, err := Replace(source, hash, ".", "!"); return got, err }},
		{"remove", func(hash string) ([]byte, error) { return Remove(source, hash) }},
	}
	for _, op := range operations {
		t.Run(op.name+" with the hash of the removed entry", func(t *testing.T) {
			if got, err := op.run(first); err == nil {
				t.Errorf("%s of a removed entry = %q, want an error", op.name, got)
			}
		})
		t.Run(op.name+" with a hash taken before the removal hits the entry that was meant", func(t *testing.T) {
			got, err := op.run(second)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(got), "- Third.\n") || strings.Contains(string(got), "- Second.") {
				t.Errorf("%s of the second entry = %q, want Second changed or gone and Third still there", op.name, got)
			}
		})
	}
	// The hash of an entry that was edited is another one, so the old hash is stale.
	edited, newHash, err := Edit(source, third, "Third, reworded.")
	if err != nil {
		t.Fatal(err)
	}
	if newHash == third {
		t.Fatal("an edit left the hash as it was")
	}
	if got, err := Remove(edited, third); err == nil {
		t.Errorf("remove with the hash from before the edit = %q, want an error", got)
	}
	if got, err := Remove(edited, newHash); err != nil || strings.Contains(string(got), "Third, reworded.") {
		t.Errorf("remove with the new hash = %q, %v", got, err)
	}
}
