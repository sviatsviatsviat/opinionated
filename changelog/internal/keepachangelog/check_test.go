package keepachangelog

import (
	"slices"
	"strings"
	"testing"
)

func lines(parts ...string) string { return strings.Join(parts, "\n") + "\n" }

const (
	unreleasedHeading = "## [Unreleased]"
	v100              = "v1.0.0"
	kindsMessage      = "must be one of Added, Changed, Deprecated, Removed, Fixed, Security"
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

func TestCheckVersion(t *testing.T) {
	released := lines(unreleasedHeading, "## [v1.0.0] - 2026-01-02", "### Added", "- a")
	tests := []struct {
		name    string
		source  string
		version string
		want    []Finding
	}{
		{name: "equal", source: released, version: "1.0.0"},
		{name: "no release yet", source: lines(unreleasedHeading), version: "0.1.0"},
		{name: "no release yet and no version", source: lines(unreleasedHeading)},
		{name: "different", source: released, version: "1.1.0", want: []Finding{{Message: "version 1.1.0 must equal the newest release 1.0.0 of the changelog"}}},
		{name: "with the v prefix", source: released, version: v100, want: []Finding{{Message: "version v1.0.0 must equal the newest release 1.0.0 of the changelog"}}},
		{name: "no version", source: released, want: []Finding{{Message: `has no "version"`}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheckVersion(Parse([]byte(tt.source)), tt.version); !slices.Equal(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckTags(t *testing.T) {
	source := lines(unreleasedHeading, "## [v1.1.0-rc.1] - 2026-01-03", "### Added", "- a", "## [v1.0.0] - 2026-01-02", "### Added", "- b")
	tests := []struct {
		name   string
		prefix string
		tags   []string
		want   []Finding
	}{
		{name: "every tag has a section", prefix: "v", tags: []string{v100, "v1.1.0-rc.1"}},
		{name: "an untagged release is fine", prefix: "v"},
		{name: "a tag without a section", prefix: "v", tags: []string{v100, "v0.9.0", "v1.1.0"}, want: []Finding{{Message: "tag v0.9.0 has no release section"}, {Message: "tag v1.1.0 has no release section"}}},
		{name: "other tags are ignored", prefix: "yeslint/v", tags: []string{"v0.9.0", "gopinionated-lint/v0.9.0", "yeslint/nightly", "yeslint/v1", "yeslint/v1.0.0"}},
		{name: "a prefixed tag without a section", prefix: "yeslint/v", tags: []string{"yeslint/v0.9.0"}, want: []Finding{{Message: "tag yeslint/v0.9.0 has no release section"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheckTags(Parse([]byte(source)), tt.prefix, tt.tags); !slices.Equal(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}
