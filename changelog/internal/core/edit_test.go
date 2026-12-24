package core

import "testing"

var editCases = []struct {
	name, source, kind string
	n                  int
	entry, want        string
}{
	{name: "the text is replaced and the marker stays", source: "## [Unreleased]\n\n### Added\n\n* a\n* b\n\n### Fixed\n\n- f\n", kind: kindAdded, n: 2, entry: "B",
		want: "## [Unreleased]\n\n### Added\n\n* a\n* B\n\n### Fixed\n\n- f\n"},
	{name: "continuation lines and nested content go with the old text", source: "## [Unreleased]\n\n### Added\n\n- a\n  more\n  - nested\n\n  ```\n  x\n  ```\n- b\n", kind: kindAdded, n: 1, entry: "A",
		want: "## [Unreleased]\n\n### Added\n\n- A\n- b\n"},
	{name: "the last entry of a loose list", source: "## [Unreleased]\n\n### Added\n\n- a\n\n- b\n\n<!-- c -->\n", kind: kindAdded, n: 2, entry: "B",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n- B\n\n<!-- c -->\n"},
	{name: "numbers run through the lists of a kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n* b\n", kind: kindAdded, n: 2, entry: "B",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n* B\n"},
	{name: "an empty bullet", source: "## [Unreleased]\n\n### Added\n\n-\n", kind: kindAdded, n: 1, entry: "a",
		want: "## [Unreleased]\n\n### Added\n\n- a\n"},
	{name: "released sections are not addressed", source: "## [Unreleased]\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n", kind: kindFixed, n: 1, entry: "F",
		want: "## [Unreleased]\n\n### Fixed\n\n- F\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"},
	{name: "a definition directly below a fenced block does not join the new text", source: "## [Unreleased]\n\n### Added\n\n- a\n  ```\n  x\n  ```\n[x]: http://x\n", kind: kindAdded, n: 1, entry: "A",
		want: "## [Unreleased]\n\n### Added\n\n- A\n\n[x]: http://x\n"},
	{name: "CRLF and no final newline", source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- b", kind: kindAdded, n: 2, entry: "B",
		want: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- B"},
}

func TestEdit(t *testing.T) {
	for _, tt := range editCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Edit([]byte(tt.source), tt.kind, tt.n, tt.entry)
			if err != nil || string(got) != tt.want {
				t.Fatalf("Edit = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestEdit_errors(t *testing.T) {
	const released = "## [Unreleased]\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	tests := []struct {
		name, source, kind, entry, want string
		n                               int
	}{
		{name: "no such entry", source: oneAddedFile, kind: kindAdded, n: 2, entry: "x", want: "no entry 2 under Added in Unreleased, it has 1"},
		{name: "entry zero", source: oneAddedFile, kind: kindAdded, n: 0, entry: "x", want: "no entry 0 under Added in Unreleased, it has 1"},
		{name: "no such kind", source: oneAddedFile, kind: kindFixed, n: 1, entry: "x", want: "no Fixed in Unreleased"},
		{name: "a released entry", source: released, kind: kindAdded, n: 1, entry: "x", want: "no Added in Unreleased"},
		{name: "no Unreleased", source: "## [1.0.0] - 2026-01-02\n", kind: kindAdded, n: 1, entry: "x", want: "there is no Unreleased section"},
		{name: "unknown kind", source: oneAddedFile, kind: "improved", n: 1, entry: "x", want: `unknown kind "improved", want one of Added, Changed, Deprecated, Removed, Fixed, Security`},
		{name: "a bad entry", source: oneAddedFile, kind: kindAdded, n: 1, entry: "- x", want: markerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Edit([]byte(tt.source), tt.kind, tt.n, tt.entry); err == nil || err.Error() != tt.want {
				t.Fatalf("Edit = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}
