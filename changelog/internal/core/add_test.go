package core

import (
	"fmt"
	"strings"
	"testing"
)

const (
	kindAdded          = "added"
	kindFixed          = "fixed"
	crlfName           = "CRLF"
	noFinalNewline     = "no final newline"
	markerError        = "the entry must not start with a list marker, it is added for you"
	emptyAboveRelease  = "## [Unreleased]\n\n## [1.0.0] - 2026-01-02\n"
	addedAboveRelease  = "## [Unreleased]\n\n### Added\n\n- a\n\n## [1.0.0] - 2026-01-02\n"
	oneAddedBare       = "## [Unreleased]\n\n### Added\n\n- a"
	trailingDefinition = "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n"
	v1                 = "1.0.0"
	v11                = "1.1.0"
	vv11               = "v1.1.0"
	vv09               = "v0.9.0"
)

const (
	unreleasedKinds = "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	oneAddedFile    = "## [Unreleased]\n\n### Added\n\n- a\n"
)

var addCases = []struct {
	name, source, kind, entry, want string
}{
	{name: "an existing kind", source: unreleasedKinds, kind: kindAdded, entry: "b",
		want: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"},
	{name: "the entry is trimmed and the kind ignores case", source: oneAddedFile, kind: "Added", entry: "  b  ",
		want: twoEntries},
	{name: "a loose list stays loose", source: "## [Unreleased]\n\n### Added\n\n- a\n\n- b\n\n### Fixed\n\n- f\n", kind: kindAdded, entry: "c",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n- b\n\n- c\n\n### Fixed\n\n- f\n"},
	{name: "the marker and indentation of the last entry", source: "## [Unreleased]\n\n### Added\n\n  * a\n", kind: kindAdded, entry: "b",
		want: "## [Unreleased]\n\n### Added\n\n  * a\n  * b\n"},
	{name: "entries run through several lists, the last marker is used", source: "## [Unreleased]\n\n### Added\n\n- a\n\n* b\n\nText.\n\n### Fixed\n\n- f\n", kind: kindAdded, entry: "c",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n* b\n* c\n\nText.\n\n### Fixed\n\n- f\n"},
	{name: "after an entry that ends in a fenced code block", source: "## [Unreleased]\n\n### Added\n\n- a\n\n  ```\n  x\n  ```\n", kind: kindAdded, entry: "b",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n  ```\n  x\n  ```\n- b\n"},
	{name: "before a comment after the last entry, with a blank line", source: "## [Unreleased]\n\n### Added\n\n- a\n<!-- c -->\n\n### Fixed\n\n- f\n", kind: kindAdded, entry: "b",
		want: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n<!-- c -->\n\n### Fixed\n\n- f\n"},
	{name: "a definition directly below the section does not join the new entry", source: "## [Unreleased]\n[x]: http://x\n", kind: kindFixed, entry: "new",
		want: "## [Unreleased]\n\n### Fixed\n\n- new\n\n[x]: http://x\n"},
	{name: "a definition directly below a fenced block does not join the new entry", source: "## [Unreleased]\n\n### Added\n\n- a\n  ```\n  x\n  ```\n[x]: http://x\n", kind: kindAdded, entry: "b",
		want: "## [Unreleased]\n\n### Added\n\n- a\n  ```\n  x\n  ```\n- b\n\n[x]: http://x\n"},
	{name: "a kind without entries", source: "## [Unreleased]\n\n### Added\n\nText.\n\n### Fixed\n\n- f\n", kind: kindAdded, entry: "a",
		want: "## [Unreleased]\n\n### Added\n\nText.\n\n- a\n\n### Fixed\n\n- f\n"},
	{name: "a kind that holds only an ordered list", source: "## [Unreleased]\n\n### Added\n\n1. one\n", kind: kindAdded, entry: "a",
		want: "## [Unreleased]\n\n### Added\n\n1. one\n\n- a\n"},
	{name: "a new kind between the kinds", source: unreleasedKinds, kind: "changed", entry: "c",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n### Changed\n\n- c\n\n### Fixed\n\n- f\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"},
	{name: "a new kind at the end before a release and link definitions", source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n## [1.0.0] - 2026-01-02\n", kind: kindFixed, entry: "f",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- f\n\n[x]: https://example.com\n\n## [1.0.0] - 2026-01-02\n"},
	{name: "a new kind in an empty Unreleased above a release", source: emptyAboveRelease, kind: kindAdded, entry: "a",
		want: addedAboveRelease},
	{name: "a new kind after content without kinds", source: "## [Unreleased]\n\nText.\n\n- loose\n", kind: kindAdded, entry: "a",
		want: "## [Unreleased]\n\nText.\n\n- loose\n\n### Added\n\n- a\n"},
	{name: "a link definition in the middle of a kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n* b\n", kind: kindAdded, entry: "c",
		want: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n* b\n* c\n"},
	{name: crlfName, source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n\r\n## [1.0.0] - 2026-01-02\r\n", kind: kindFixed, entry: "f",
		want: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n\r\n### Fixed\r\n\r\n- f\r\n\r\n## [1.0.0] - 2026-01-02\r\n"},
	{name: noFinalNewline, source: oneAddedBare, kind: kindAdded, entry: "b",
		want: "## [Unreleased]\n\n### Added\n\n- a\n- b"},
	{name: "no Unreleased before the first section", source: "# Changelog\n\nText.\n\n## [1.0.0] - 2026-01-02\n", kind: kindAdded, entry: "a",
		want: "# Changelog\n\nText.\n\n## [Unreleased]\n\n### Added\n\n- a\n\n## [1.0.0] - 2026-01-02\n"},
	{name: "no Unreleased and no sections, before link definitions", source: "# Changelog\n\n[x]: https://example.com\n", kind: kindAdded, entry: "a",
		want: "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n"},
	{name: "an empty file", source: "", kind: kindAdded, entry: "a", want: "## [Unreleased]\n\n### Added\n\n- a\n"},
}

func TestAdd(t *testing.T) {
	for _, tt := range addCases {
		t.Run(tt.name, func(t *testing.T) {
			got, hash, err := Add([]byte(tt.source), tt.kind, tt.entry)
			if err != nil || string(got) != tt.want {
				t.Fatalf("Add = %q, %v, want %q", got, err, tt.want)
			}
			if want := entryHash(tt.kind, strings.TrimSpace(tt.entry)); hash != want {
				t.Errorf("hash of the new entry = %q, want %q", hash, want)
			}
			if line, err := Summary(got, hash); err != nil || !strings.HasSuffix(line, ": "+strings.TrimSpace(tt.entry)) {
				t.Errorf("Summary of the new entry %s = %q, %v, want it to end with %q", hash, line, err, strings.TrimSpace(tt.entry))
			}
		})
	}
}

const onlyMarkers = "the entry must not be only - or * characters, a list item of them is a thematic break"

func TestAdd_hiddenEntry(t *testing.T) {
	tests := []struct{ name, source, kind, want string }{
		{name: "an unclosed comment", source: "## [Unreleased]\n\n### Added\n\n- a\n\n<!-- todo", kind: kindFixed,
			want: `the entry "new" would not be an entry under Fixed in Unreleased with everything else unchanged, it would be read as part of other content, such as an unclosed code fence or comment`},
		{name: "an empty bullet that CRLF changes", source: "## [Unreleased]\r\n\r\n### Added\r\n- a\r\n\r\n-", kind: kindFixed,
			want: `the entry "new" would not be an entry under Fixed in Unreleased with everything else unchanged, it would be read as part of other content, such as an unclosed code fence or comment`},
		{name: "an indented heading that the new item would swallow", source: "## [Unreleased]\n\n   ### Fixed\n\n   - f\n", kind: kindAdded,
			want: `the entry "new" would not be an entry under Added in Unreleased with everything else unchanged, it would be read as part of other content, such as an unclosed code fence or comment`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _, err := Add([]byte(tt.source), tt.kind, "new"); err == nil || err.Error() != tt.want {
				t.Fatalf("Add = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}

func TestAdd_errors(t *testing.T) {
	tests := []struct{ name, kind, entry, want string }{
		{name: "unknown kind", kind: "improved", entry: "a", want: `unknown kind "improved", want one of Added, Changed, Deprecated, Removed, Fixed, Security`},
		{name: "empty", kind: kindAdded, entry: "  ", want: "the entry is empty"},
		{name: "several lines", kind: kindAdded, entry: "a\nb", want: "the entry must be one line"},
		{name: "a dash marker", kind: kindAdded, entry: "- a", want: markerError},
		{name: "a star marker alone", kind: kindAdded, entry: "*", want: markerError},
		{name: "a thematic break", kind: kindAdded, entry: "---", want: onlyMarkers},
		{name: "stars with spaces", kind: kindAdded, entry: "** *", want: onlyMarkers},
		{name: "stars", kind: kindAdded, entry: "**", want: onlyMarkers},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _, err := Add([]byte(oneAddedFile), tt.kind, tt.entry); err == nil || err.Error() != tt.want {
				t.Fatalf("Add = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}

func TestAdd_alreadyThere(t *testing.T) {
	existing := func(kind, text string) string {
		return fmt.Sprintf("the entry is already there as %s %s: %s", kind, entryHash(kind, text), text)
	}
	tests := []struct{ name, source, kind, entry, want string }{
		{name: "the same text", source: oneAddedFile, kind: kindAdded, entry: "a", want: existing(kindAdded, "a")},
		{name: "the second entry", source: twoEntries, kind: kindAdded, entry: " b ", want: existing(kindAdded, "b")},
		{name: "whitespace and continuation lines do not matter", source: "## [Unreleased]\n\n### Added\n\n- one  two\n  three\n", kind: "ADDED", entry: "one two three", want: existing(kindAdded, "one two three")},
		{name: "a second list of the kind", source: "## [Unreleased]\n\n### Added\n\n- a\n\nText.\n\n- b\n", kind: kindAdded, entry: "b", want: existing(kindAdded, "b")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _, err := Add([]byte(tt.source), tt.kind, tt.entry); err == nil || err.Error() != tt.want {
				t.Fatalf("Add = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}

func TestAdd_sameTextElsewhere(t *testing.T) {
	const source = "## [Unreleased]\n\n### Added\n\n- a\n\n### Fixed\n\n- x\n\n## [1.0.0] - 2026-01-02\n\n### Fixed\n\n- f\n"
	for _, tt := range []struct{ name, kind, entry string }{
		{name: "another kind", kind: kindFixed, entry: "a"},
		{name: "a release", kind: kindFixed, entry: "f"},
		{name: "a longer text", kind: kindAdded, entry: "a b"},
		{name: "a different case", kind: kindAdded, entry: "A"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := Add([]byte(source), tt.kind, tt.entry); err != nil {
				t.Fatalf("Add = %v, want the entry added", err)
			}
		})
	}
}
