package core

import "testing"

var removeCases = []struct {
	name, source, kind string
	n                  int
	want               string
}{
	{name: "no setext heading is made of the paragraph above and a thematic break", source: "## [Unreleased]\n\n### Added\n\nIntro.\n- a\n\n---\n\n- b\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Added\n\nIntro.\n\n---\n\n- b\n"},
	{name: "two paragraphs do not merge", source: "## [Unreleased]\n\n### Added\n\nIntro.\n- a\n\nOutro.\n\n- b\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Added\n\nIntro.\n\nOutro.\n\n- b\n"},
	{name: "the next line is not a lazy continuation of the item above", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n  ```\n  x\n  ```\nText.\n", kind: kindAdded, n: 2,
		want: "## [Unreleased]\n\n### Added\n\n- a\n\nText.\n"},
	{name: "an empty bullet below a paragraph is not read as a setext underline", source: "## [Unreleased]\n\n### Added\n\nText\n- i\n\n-\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Added\n\nText\n\n-\n"},
	{name: "the paragraph above stays directly above an item of the list", source: "## [Unreleased]\n\n### Added\n\nIntro.\n- a\n- b\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Added\n\nIntro.\n- b\n"},
	{name: "the first entry", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- f\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Added\n\n- b\n\n### Fixed\n\n- f\n"},
	{name: "a middle entry with nested content", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n  - nested\n- c\n", kind: kindAdded, n: 2,
		want: "## [Unreleased]\n\n### Added\n\n- a\n- c\n"},
	{name: "the last entry of several", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- f\n", kind: kindAdded, n: 2,
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n"},
	{name: "entries of a loose list", source: "## [Unreleased]\n\n### Added\n\n- a\n\n- b\n\n- c\n\n### Fixed\n\n- f\n", kind: kindAdded, n: 2,
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n- c\n\n### Fixed\n\n- f\n"},
	{name: "the first of a loose list", source: "## [Unreleased]\n\n### Added\n\n- a\n\n- b\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Added\n\n- b\n"},
	{name: "an entry that ends in a fenced code block", source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n  ```\n  x\n  ```\n\n### Fixed\n\n- f\n", kind: kindAdded, n: 2,
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n"},
	{name: "the only entry takes the kind along", source: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n"},
	{name: "the only entry of the last kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n", kind: kindFixed, n: 1,
		want: addedAboveRelease},
	{name: "the only entry of the only kind", source: addedAboveRelease, kind: kindAdded, n: 1,
		want: emptyAboveRelease},
	{name: "the only entry at the end of the file", source: "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n", kind: kindAdded, n: 1,
		want: "# Changelog\n\n## [Unreleased]\n"},
	{name: "trailing link definitions stay", source: trailingDefinition, kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n[x]: https://example.com\n"},
	{name: "a link definition before the next kind stays", source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n### Fixed\n\n- f\n", kind: kindFixed, n: 1,
		want: trailingDefinition},
	{name: "a link definition in the middle keeps the kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n* b\n", kind: kindAdded, n: 2,
		want: trailingDefinition},
	{name: "the kind stays when other content is under it", source: "## [Unreleased]\n\n### Added\n\nText.\n\n- a\n\n<!-- c -->\n\n### Fixed\n\n- f\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Added\n\nText.\n\n<!-- c -->\n\n### Fixed\n\n- f\n"},
	{name: "the kind stays when content follows the only list", source: "## [Unreleased]\n\n### Added\n\n- a\n\nText.\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Added\n\nText.\n"},
	{name: "an indented heading goes with its kind", source: "## [Unreleased]\n\n   ### Added\n\n   - a\n\n### Fixed\n\n- f\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\n\n### Fixed\n\n- f\n"},
	{name: "numbers run through the lists of a kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n* b\n\n+ c\n", kind: kindAdded, n: 2,
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n+ c\n"},
	{name: crlfName, source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- b\r\n\r\n### Fixed\r\n\r\n- f\r\n", kind: kindAdded, n: 1,
		want: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- b\r\n\r\n### Fixed\r\n\r\n- f\r\n"},
	{name: noFinalNewline, source: "## [Unreleased]\n\n### Added\n\n- a\n- b", kind: kindAdded, n: 2,
		want: oneAddedBare},
}

func TestRemove(t *testing.T) {
	for _, tt := range removeCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Remove([]byte(tt.source), tt.kind, tt.n)
			if err != nil || string(got) != tt.want {
				t.Fatalf("Remove = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestRemove_errors(t *testing.T) {
	tests := []struct {
		name, source, kind, want string
		n                        int
	}{
		{name: "no such entry", source: oneAddedFile, kind: kindAdded, n: 3, want: "no entry 3 under Added in Unreleased, it has 1"},
		{name: "no such kind", source: oneAddedFile, kind: "security", n: 1, want: "no Security in Unreleased"},
		{name: "indented content below would join the entry above", source: "## [Unreleased]\n\n### Added\n\n+ c\n-\n\n   ### Fixed\n", kind: kindAdded, n: 2, want: "removing entry 2 under Added would change other entries, as indented content below it would join the entry above"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Remove([]byte(tt.source), tt.kind, tt.n); err == nil || err.Error() != tt.want {
				t.Fatalf("Remove = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}
