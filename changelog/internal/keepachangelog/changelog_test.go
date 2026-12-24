package keepachangelog

import (
	"fmt"
	"strings"
	"testing"
)

const oneAdded = "Unreleased|[Unreleased]|1 Added@3[1=- a]"

func summary(source string) []string {
	var out []string
	for _, s := range Parse([]byte(source)).Sections {
		parts := []string{fmt.Sprintf("%s|%s|%d", s.Label, s.Title, s.Line)}
		for _, k := range s.Kinds {
			entries := make([]string, len(k.Entries))
			for i, e := range k.Entries {
				first, _, _ := strings.Cut(source[e.Offset:], "\n")
				entries[i] = fmt.Sprintf("%d=%s", e.Number, strings.TrimSpace(first))
			}
			parts = append(parts, fmt.Sprintf("%s@%d[%s]", k.Name, k.Line, strings.Join(entries, ";")))
		}
		out = append(out, strings.Join(parts, " "))
	}
	return out
}

var parseCases = []struct {
	name   string
	source string
	want   []string
}{
	{
		name:   "sections, kinds and entries",
		source: "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- c\n\n## [1.0.0] - 2026-01-02\n\n### Added\n\n- d\n",
		want: []string{
			"Unreleased|[Unreleased]|3 Added@5[1=- a;2=- b] Fixed@10[1=- c]",
			"1.0.0|[1.0.0] - 2026-01-02|14 Added@16[1=- d]",
		},
	},
	{
		name:   "headings and lists in fences are ignored",
		source: "## [Unreleased]\n\n### Added\n\n````md\n```\n## [1.0.0] - 2026-01-02\n### Fixed\n````\n\n~~~\n- x\n~~~\n\n- a\n",
		want:   []string{oneAdded},
	},
	{
		name:   "headings and lists in comments are ignored",
		source: "## [Unreleased]\n\n<!--\n## [1.0.0] - 2026-01-02\n### Fixed\n- x\n-->\n\n### Added\n\n- a\n",
		want:   []string{"Unreleased|[Unreleased]|1 Added@9[1=- a]"},
	},
	{
		name:   "nested lists are not entries",
		source: "## [Unreleased]\n\n### Added\n\n- a\n  - nested\n    - deeper\n- b\n",
		want:   []string{"Unreleased|[Unreleased]|1 Added@3[1=- a;2=- b]"},
	},
	{
		name:   "entries count through several lists of a kind",
		source: "## [Unreleased]\n\n### Added\n\n- a\n- b\n\n* c\n\nText.\n\n+ d\n\n1. ordered\n\n### Fixed\n\n- e\n",
		want:   []string{"Unreleased|[Unreleased]|1 Added@3[1=- a;2=- b;3=* c;4=+ d] Fixed@16[1=- e]"},
	},
	{
		name:   "CRLF line ends",
		source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- b\r\n",
		want:   []string{"Unreleased|[Unreleased]|1 Added@3[1=- a;2=- b]"},
	},
	{
		name:   "no final newline",
		source: "## [Unreleased]\n\n### Added\n\n- a",
		want:   []string{oneAdded},
	},
	{
		name:   "a link definition in the middle keeps the section and kind open",
		source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n- b\n\n### Fixed\n\n- c\n",
		want:   []string{"Unreleased|[Unreleased]|1 Added@3[1=- a;2=- b] Fixed@11[1=- c]"},
	},
	{
		name:   "an empty bullet keeps its number",
		source: "## [Unreleased]\n\n### Added\n\n- a\n-\n- c\n",
		want:   []string{"Unreleased|[Unreleased]|1 Added@3[1=- a;2=-;3=- c]"},
	},
	{
		name:   "a heading without brackets is labelled by its first word",
		source: "## v1.2.0 - 2026-01-02\n\n### Added\n\n- a\n",
		want:   []string{"v1.2.0|v1.2.0 - 2026-01-02|1 Added@3[1=- a]"},
	},
	{
		name:   "an h1 ends the section and entries outside a kind are not counted",
		source: "## [Unreleased]\n\n- loose\n\n# Other\n\n### Added\n\n- x\n",
		want:   []string{"Unreleased|[Unreleased]|1"},
	},
	{
		name:   "no headings",
		source: "Just text.\n",
	},
}

func TestParse(t *testing.T) {
	for _, tt := range parseCases {
		t.Run(tt.name, func(t *testing.T) {
			got := summary(tt.source)
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Fatalf("sections = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestChangelog_Find(t *testing.T) {
	changelog := Parse([]byte("## [Unreleased]\n\n## [v1.2.0] - 2026-01-02\n\n## 1.1.0 - 2026-01-01\n\n## [vendor]\n"))
	tests := []struct {
		version string
		want    string
	}{
		{version: "Unreleased", want: "[Unreleased]"},
		{version: "unreleased", want: "[Unreleased]"},
		{version: "1.2.0", want: "[v1.2.0] - 2026-01-02"},
		{version: "v1.2.0", want: "[v1.2.0] - 2026-01-02"},
		{version: "V1.1.0", want: "1.1.0 - 2026-01-01"},
		{version: "vendor", want: "[vendor]"},
		{version: "endor"},
		{version: "1.3.0"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			section, ok := changelog.Find(tt.version)
			if ok != (tt.want != "") || section.Title != tt.want {
				t.Fatalf("Find(%q) = %q, %t, want %q", tt.version, section.Title, ok, tt.want)
			}
		})
	}
}
