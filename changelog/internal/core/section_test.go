package core

import (
	"regexp"
	"testing"
)

var hashToken = regexp.MustCompile(`\{(\w+)\|([^}]*)\}`)

func expandHashes(text string) string {
	return hashToken.ReplaceAllStringFunc(text, func(token string) string {
		m := hashToken.FindStringSubmatch(token)
		return entryHash(m[1], m[2]) + ":"
	})
}

func TestSection(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		raw, shown string
	}{
		{
			name:   "hashes replace the markers and everything else stays",
			source: "# Changelog\n\n## [Unreleased]\n\nIntro.\n\n### Added\n\n- a\n  - nested\n\n  ```\n  - code\n  ```\n- b\n\n* c\n\n### Fixed\n\n- d\n\n## [1.0.0] - 2026-01-02\n\n- other\n",
			raw:    "Intro.\n\n### Added\n\n- a\n  - nested\n\n  ```\n  - code\n  ```\n- b\n\n* c\n\n### Fixed\n\n- d\n",
			shown:  "Intro.\n\n### Added\n\n{added|a - nested ``` - code ```} a\n  - nested\n\n  ```\n  - code\n  ```\n{added|b} b\n\n{added|c} c\n\n### Fixed\n\n{fixed|d} d\n",
		},
		{
			name:   "an empty section",
			source: emptyAboveRelease,
		},
		{
			name:   "no final newline, trailing link definitions and a comment",
			source: "## [Unreleased]\n\n### Added\n\n- a\n<!-- c -->\n\n[x]: https://example.com",
			raw:    "### Added\n\n- a\n<!-- c -->\n",
			shown:  "### Added\n\n{added|a} a\n<!-- c -->\n",
		},
		{
			name:   "a link definition in the middle stays, trailing ones do not",
			source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n- b\n\n[y]: https://example.com\n",
			raw:    "### Added\n\n- a\n\n[x]: https://example.com\n\n- b\n",
			shown:  "### Added\n\n{added|a} a\n\n[x]: https://example.com\n\n{added|b} b\n",
		},
		{
			name:   "the first line keeps its indentation",
			source: "## [Unreleased]\n\n\n  \n  - loose\n\n### Added\n\n- a\n",
			raw:    "  - loose\n\n### Added\n\n- a\n",
			shown:  "  - loose\n\n### Added\n\n{added|a} a\n",
		},
		{
			name:   "CRLF line ends",
			source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- b\r\n",
			raw:    "### Added\r\n\r\n- a\r\n- b\n",
			shown:  "### Added\r\n\r\n{added|a} a\r\n{added|b} b\n",
		},
		{
			name:   "ordered lists and lists outside a kind keep their markers",
			source: "## [Unreleased]\n\n- loose\n\n### Added\n\n1. one\n\n- a\n",
			raw:    "- loose\n\n### Added\n\n1. one\n\n- a\n",
			shown:  "- loose\n\n### Added\n\n1. one\n\n{added|a} a\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			section, ok := Parse([]byte(tt.source)).Find("unreleased")
			if !ok {
				t.Fatal("no Unreleased section")
			}
			if got := section.Raw([]byte(tt.source)); got != tt.raw {
				t.Errorf("Raw = %q, want %q", got, tt.raw)
			}
			if got := section.Labeled([]byte(tt.source)); got != expandHashes(tt.shown) {
				t.Errorf("Labeled = %q, want %q", got, expandHashes(tt.shown))
			}
		})
	}
}
