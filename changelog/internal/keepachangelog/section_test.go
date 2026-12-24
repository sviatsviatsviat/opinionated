package keepachangelog

import "testing"

func TestSection(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		raw, shown string
	}{
		{
			name:   "numbers restart per kind and everything else stays",
			source: "# Changelog\n\n## [Unreleased]\n\nIntro.\n\n### Added\n\n- a\n  - nested\n\n  ```\n  - code\n  ```\n- b\n\n* c\n\n### Fixed\n\n- d\n\n## [1.0.0] - 2026-01-02\n\n- other\n",
			raw:    "Intro.\n\n### Added\n\n- a\n  - nested\n\n  ```\n  - code\n  ```\n- b\n\n* c\n\n### Fixed\n\n- d\n",
			shown:  "Intro.\n\n### Added\n\n1. a\n  - nested\n\n  ```\n  - code\n  ```\n2. b\n\n3. c\n\n### Fixed\n\n1. d\n",
		},
		{
			name:   "an empty section",
			source: "## [Unreleased]\n\n## [1.0.0] - 2026-01-02\n",
		},
		{
			name:   "no final newline, trailing link definitions and a comment",
			source: "## [Unreleased]\n\n### Added\n\n- a\n<!-- c -->\n\n[x]: https://example.com",
			raw:    "### Added\n\n- a\n<!-- c -->\n",
			shown:  "### Added\n\n1. a\n<!-- c -->\n",
		},
		{
			name:   "a link definition in the middle stays, trailing ones do not",
			source: "## [Unreleased]\n\n### Added\n\n- a\n\n[x]: https://example.com\n\n- b\n\n[y]: https://example.com\n",
			raw:    "### Added\n\n- a\n\n[x]: https://example.com\n\n- b\n",
			shown:  "### Added\n\n1. a\n\n[x]: https://example.com\n\n2. b\n",
		},
		{
			name:   "the first line keeps its indentation",
			source: "## [Unreleased]\n\n\n  \n  - loose\n\n### Added\n\n- a\n",
			raw:    "  - loose\n\n### Added\n\n- a\n",
			shown:  "  - loose\n\n### Added\n\n1. a\n",
		},
		{
			name:   "CRLF line ends",
			source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- b\r\n",
			raw:    "### Added\r\n\r\n- a\r\n- b\n",
			shown:  "### Added\r\n\r\n1. a\r\n2. b\n",
		},
		{
			name:   "ordered lists and lists outside a kind keep their markers",
			source: "## [Unreleased]\n\n- loose\n\n### Added\n\n1. one\n\n- a\n",
			raw:    "- loose\n\n### Added\n\n1. one\n\n- a\n",
			shown:  "- loose\n\n### Added\n\n1. one\n\n1. a\n",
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
			if got := section.Numbered([]byte(tt.source)); got != tt.shown {
				t.Errorf("Numbered = %q, want %q", got, tt.shown)
			}
		})
	}
}
