package core

import (
	"fmt"
	"testing"
)

var removeCases = []struct {
	name, source, kind string
	target             string
	want               string
}{
	{name: "no setext heading is made of the paragraph above and a thematic break", source: "## [Unreleased]\n\n### Added\n\nIntro.\n- a\n\n---\n\n- b\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Added\n\nIntro.\n\n---\n\n- b\n"},
	{name: "two paragraphs do not merge", source: "## [Unreleased]\n\n### Added\n\nIntro.\n- a\n\nOutro.\n\n- b\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Added\n\nIntro.\n\nOutro.\n\n- b\n"},
	{name: "the next line is not a lazy continuation of the item above", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n  ```\n  x\n  ```\nText.\n", kind: kindAdded, target: "b ``` x ```",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\nText.\n"},
	{name: "an empty bullet below a paragraph is not read as a setext underline", source: "## [Unreleased]\n\n### Added\n\nText\n- i\n\n-\n", kind: kindAdded, target: "i",
		want: "## [Unreleased]\n\n### Added\n\nText\n\n-\n"},
	{name: "the paragraph above stays directly above an item of the list", source: "## [Unreleased]\n\n### Added\n\nIntro.\n- a\n- b\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Added\n\nIntro.\n- b\n"},
	{name: "the first entry", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- f\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Added\n\n- b\n\n### Fixed\n\n- f\n"},
	{name: "a middle entry with nested content", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n  - nested\n- c\n", kind: kindAdded, target: "b - nested",
		want: "## [Unreleased]\n\n### Added\n\n- a\n- c\n"},
	{name: "the last entry of several", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- f\n", kind: kindAdded, target: "b",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n"},
	{name: "entries of a loose list", source: "## [Unreleased]\n\n### Added\n\n- a\n\n- b\n\n- c\n\n### Fixed\n\n- f\n", kind: kindAdded, target: "b",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n- c\n\n### Fixed\n\n- f\n"},
	{name: "the first of a loose list", source: "## [Unreleased]\n\n### Added\n\n- a\n\n- b\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Added\n\n- b\n"},
	{name: "an entry that ends in a fenced code block", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n  ```\n  x\n  ```\n\n### Fixed\n\n- f\n", kind: kindAdded, target: "b ``` x ```",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n"},
	{name: "the only entry takes the kind along", source: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n"},
	{name: "the only entry of the last kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n", kind: kindFixed, target: "f",
		want: addedAboveRelease},
	{name: "the only entry of the only kind", source: addedAboveRelease, kind: kindAdded, target: "a",
		want: emptyAboveRelease},
	{name: "the only entry at the end of the file", source: "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n", kind: kindAdded, target: "a",
		want: "# Changelog\n\n## [Unreleased]\n"},
	{name: "trailing link definitions stay", source: trailingDefinition, kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n[x]: https://example.com\n"},
	{name: "a link definition before the next kind stays", source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n### Fixed\n\n- f\n", kind: kindFixed, target: "f",
		want: trailingDefinition},
	{name: "a link definition in the middle keeps the kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n* b\n", kind: kindAdded, target: "b",
		want: trailingDefinition},
	{name: "the kind stays when other content is under it", source: "## [Unreleased]\n\n### Added\n\nText.\n\n- a\n\n<!-- c -->\n\n### Fixed\n\n- f\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Added\n\nText.\n\n<!-- c -->\n\n### Fixed\n\n- f\n"},
	{name: "the kind stays when content follows the only list", source: "## [Unreleased]\n\n### Added\n\n- a\n\nText.\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Added\n\nText.\n"},
	{name: "an indented heading goes with its kind", source: "## [Unreleased]\n\n   ### Added\n\n   - a\n\n### Fixed\n\n- f\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\n\n### Fixed\n\n- f\n"},
	{name: "an entry of the third list of a kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n* b\n\n+ c\n", kind: kindAdded, target: "b",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n+ c\n"},
	{name: crlfName, source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- b\r\n\r\n### Fixed\r\n\r\n- f\r\n", kind: kindAdded, target: "a",
		want: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- b\r\n\r\n### Fixed\r\n\r\n- f\r\n"},
	{name: noFinalNewline, source: "## [Unreleased]\n\n### Added\n\n- a\n- b", kind: kindAdded, target: "b",
		want: oneAddedBare},
}

func TestRemove(t *testing.T) {
	for _, tt := range removeCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Remove([]byte(tt.source), entryHash(tt.kind, tt.target))
			if err != nil || string(got) != tt.want {
				t.Fatalf("Remove = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestRemove_errors(t *testing.T) {
	a, c := entryHash(kindAdded, "a"), entryHash(kindAdded, "c")
	tests := []struct{ name, source, hash, want string }{
		{name: "no such entry", source: oneAddedFile, hash: c, want: fmt.Sprintf("no entry %s in Unreleased; the hash of an entry changes when it is edited and a removed entry has none, so take the current one from show or search", c)},
		{name: "an entry of another kind", source: oneAddedFile, hash: entryHash("security", "a"), want: fmt.Sprintf("no entry %s in Unreleased; the hash of an entry changes when it is edited and a removed entry has none, so take the current one from show or search", entryHash("security", "a"))},
		{name: aNumber, source: oneAddedFile, hash: "1", want: fmt.Sprintf(notHash, "1")},
		{name: "a released entry", source: "## [Unreleased]\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- a\n", hash: a, want: fmt.Sprintf("entry %s is in 1.0.0, and only Unreleased can be edited", a)},
		{name: "two entries with the hash", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n-  a\n", hash: a, want: fmt.Sprintf("2 entries in Unreleased have the hash %s, on lines 5, 7: entries of the same kind and text cannot be told apart, and neither can the rare entries whose hashes collide, so change one of them in the file by hand", a)},
		{name: "indented content below would join the entry above", source: "## [Unreleased]\n\n### Added\n\n+ c\n-\n\n   ### Fixed\n", hash: entryHash(kindAdded, ""), want: fmt.Sprintf("removing entry %s under Added would change other entries, as indented content below it would join the entry above", entryHash(kindAdded, ""))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Remove([]byte(tt.source), tt.hash); err == nil || err.Error() != tt.want {
				t.Fatalf("Remove = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}
