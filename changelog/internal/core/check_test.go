package core

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func lines(parts ...string) string { return strings.Join(parts, "\n") + "\n" }

const (
	unreleasedHeading = "## [Unreleased]"
	v100              = "v1.0.0"
	kindsMessage      = "must be one of Added, Changed, Deprecated, Removed, Fixed, Security"
	repeatMessage     = "entry %s under Added has the hash of an earlier entry, so it repeats it or, rarely, collides with it, and neither can be named"
)

var checkCases = []struct {
	name   string
	source string
	want   []Finding
}{
	{
		name: "a clean changelog with pre-releases and link definitions",
		source: lines("# Changelog", "", unreleasedHeading, "", "### Added", "", "- a",
			"", "## [v1.0.0] - 2026-01-02", "", "### Fixed", "", "- b", "", "## [v1.0.0-rc.10] - 2026-01-01", "", "- not in a kind", "### Added", "- c",
			"", "## [v1.0.0-rc.9] - 2026-01-01", "### Added", "- d", "", "[Unreleased]: https://example.com"),
	},
	{
		name:   "an empty file",
		source: "",
		want:   []Finding{{Line: 1, Message: `the first section must be "## [Unreleased]"`}},
	},
	{
		name:   "the first section is not Unreleased",
		source: lines("## [1.0.0] - 2026-01-02", "### Added", "- a"),
		want:   []Finding{{Line: 1, Message: `the first section must be "## [Unreleased]"`}},
	},
	{
		name:   "a release heading without a date or with a bad date",
		source: lines(unreleasedHeading, "## [1.0.0]", "### Added", "- a", "## [0.9.0] - 2026-02-30", "### Added", "- b"),
		want: []Finding{
			{Line: 2, Message: `"## [1.0.0]" must be "## [X.Y.Z] - YYYY-MM-DD"`},
			{Line: 5, Message: `"## [0.9.0] - 2026-02-30" must be "## [X.Y.Z] - YYYY-MM-DD"`},
		},
	},
	{
		name:   "a release version that is not SemVer",
		source: lines(unreleasedHeading, "## [1.0] - 2026-01-02", "### Added", "- a"),
		want:   []Finding{{Line: 2, Message: `"## [1.0] - 2026-01-02" must be "## [X.Y.Z] - YYYY-MM-DD"`}},
	},
	{
		name:   "a second Unreleased section",
		source: lines(unreleasedHeading, "## [Unreleased]", "### Added", "- a"),
		want:   []Finding{{Line: 2, Message: `"## [Unreleased]" must be "## [X.Y.Z] - YYYY-MM-DD"`}},
	},
	{
		name:   "the v prefix of the oldest release is required everywhere",
		source: lines(unreleasedHeading, "## [1.2.0] - 2026-01-03", "### Added", "- a", "## [v1.1.0] - 2026-01-02", "### Added", "- b", "## [v1.0.0] - 2026-01-01", "### Added", "- c"),
		want:   []Finding{{Line: 2, Message: `"## [1.2.0] - 2026-01-03" must be "## [vX.Y.Z] - YYYY-MM-DD"`}},
	},
	{
		name:   "the v prefix is forbidden when the oldest release lacks it",
		source: lines(unreleasedHeading, "## [v1.0.0] - 2026-01-02", "### Added", "- a", "## [0.9.0] - 2026-01-01", "### Added", "- b"),
		want:   []Finding{{Line: 2, Message: `"## [v1.0.0] - 2026-01-02" must be "## [X.Y.Z] - YYYY-MM-DD"`}},
	},
	{
		name:   "the v prefix is read from a heading without a date",
		source: lines(unreleasedHeading, "## [v1.0.0]", "### Added", "- a"),
		want:   []Finding{{Line: 2, Message: `"## [v1.0.0]" must be "## [vX.Y.Z] - YYYY-MM-DD"`}},
	},
	{
		name:   "an empty bullet is not an entry",
		source: lines(unreleasedHeading, "## [1.0.0] - 2026-01-02", "### Added", "-"),
		want:   []Finding{{Line: 2, Message: "release 1.0.0 has no entries"}},
	},
	{
		name:   "entries outside a kind are entries of the release",
		source: lines(unreleasedHeading, "## [1.0.0] - 2026-01-02", "", "- First release."),
	},
	{
		name:   "a yanked release is a release like any other",
		source: lines(unreleasedHeading, "## [1.1.0] - 2026-01-03 [YANKED]", "### Added", "- a", "## [1.2.0] - 2026-01-02 [YANKED]"),
		want: []Finding{
			{Line: 5, Message: "release 1.2.0 has no entries"},
			{Line: 5, Message: "release 1.2.0 must be older than 1.1.0 above it"},
		},
	},
	{
		name:   "only [YANKED] may follow the date",
		source: lines(unreleasedHeading, "## [1.0.0] - 2026-01-02 [BROKEN]", "### Added", "- a"),
		want:   []Finding{{Line: 2, Message: `"## [1.0.0] - 2026-01-02 [BROKEN]" must be "## [X.Y.Z] - YYYY-MM-DD"`}},
	},
	{
		name:   "a heading without brackets keeps its v prefix",
		source: lines(unreleasedHeading, "## v1.2.0 - 2026-01-03", "### Added", "- a"),
		want:   []Finding{{Line: 2, Message: `"## v1.2.0 - 2026-01-03" must be "## [vX.Y.Z] - YYYY-MM-DD"`}},
	},
	{
		name:   "a heading that is not a version does not set the v prefix",
		source: lines(unreleasedHeading, "## [v1.2.0] - 2026-01-03", "### Added", "- a", "## 2025 and earlier", "- b", "## 2024-05-01", "- c"),
		want: []Finding{
			{Line: 5, Message: `"## 2025 and earlier" must be "## [vX.Y.Z] - YYYY-MM-DD"`},
			{Line: 7, Message: `"## 2024-05-01" must be "## [vX.Y.Z] - YYYY-MM-DD"`},
		},
	},
	{
		name:   "a release without entries",
		source: lines(unreleasedHeading, "## [1.0.0] - 2026-01-02", "### Added", "", "Text only."),
		want:   []Finding{{Line: 2, Message: "release 1.0.0 has no entries"}},
	},
	{
		name:   "a release that repeats or follows an older one",
		source: lines(unreleasedHeading, "## [1.0.0-rc.1] - 2026-01-03", "### Added", "- a", "## [1.0.0] - 2026-01-02", "### Added", "- b", "## [1.0.0] - 2026-01-01", "### Added", "- c"),
		want: []Finding{
			{Line: 5, Message: "release 1.0.0 must be older than 1.0.0-rc.1 above it"},
			{Line: 8, Message: "release 1.0.0 must be older than 1.0.0 above it"},
		},
	},
	{
		name:   "an unknown or repeated kind",
		source: lines(unreleasedHeading, "### Improved", "### Added", "- a", "### Added", "### added"),
		want: []Finding{
			{Line: 2, Message: `"### Improved" ` + kindsMessage},
			{Line: 5, Message: `"### Added" appears twice in the section`},
			{Line: 6, Message: `"### added" ` + kindsMessage},
		},
	},
	{
		name:   "an entry repeated under Unreleased, in one kind only, and the same text under another",
		source: lines(unreleasedHeading, "", "### Added", "", "- a", "- b", "- a", "", "Text.", "", "- b", "", "### Fixed", "", "- a", "", "## [v1.0.0] - 2026-01-02", "", "### Added", "", "- a", "- a"),
		want: []Finding{
			{Line: 7, Message: fmt.Sprintf(repeatMessage, entryHash("added", "a"))},
			{Line: 11, Message: fmt.Sprintf(repeatMessage, entryHash("added", "b"))},
		},
	},
	{
		name:   "CRLF line ends and no final newline",
		source: strings.Join([]string{unreleasedHeading, "## [1.0.0] - 2026-01-02", "### Added", "* a"}, "\r\n"),
	},
	{
		name:   "headings in fences and comments are not sections",
		source: lines(unreleasedHeading, "```", "## [bad]", "### Other", "```", "<!--", "## [bad]", "-->"),
	},
}

func TestCheck(t *testing.T) {
	for _, tt := range checkCases {
		t.Run(tt.name, func(t *testing.T) {
			if got := Check(Parse([]byte(tt.source))); !slices.Equal(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}
