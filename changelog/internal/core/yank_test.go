package core

import "testing"

func TestYank(t *testing.T) {
	tests := []struct{ name, source, version, want string }{
		{name: "only the release asked for", source: "## [Unreleased]\n\n## [1.1.0] - 2026-01-02\n\n- b\n\n## [1.0.0] - 2026-01-01\n\n- a\n", version: v1,
			want: "## [Unreleased]\n\n## [1.1.0] - 2026-01-02\n\n- b\n\n## [1.0.0] - 2026-01-01 [YANKED]\n\n- a\n"},
		{name: "a version without the v prefix of the heading", source: "## [v1.1.0] - 2026-01-02\n\n- a\n", version: v11,
			want: "## [v1.1.0] - 2026-01-02 [YANKED]\n\n- a\n"},
		{name: "a version with a v prefix the heading lacks", source: "## [1.1.0] - 2026-01-02\n\n- a\n", version: vv11,
			want: "## [1.1.0] - 2026-01-02 [YANKED]\n\n- a\n"},
		{name: "an indented heading with spaces at its end", source: "  ## [1.1.0] - 2026-01-02  \n- a\n", version: v11,
			want: "  ## [1.1.0] - 2026-01-02 [YANKED]  \n- a\n"},
		{name: "a heading with a non-breaking space at its end", source: "## [1.1.0] - 2026-01-02\u00a0\n\n- a\n", version: v11,
			want: "## [1.1.0] - 2026-01-02 [YANKED]\u00a0\n\n- a\n"},
		{name: "an underlined heading", source: "[1.1.0] - 2026-01-02\n---\n\n- a\n", version: v11,
			want: "[1.1.0] - 2026-01-02 [YANKED]\n---\n\n- a\n"},
		{name: "a heading in a code fence is not the release", source: "## [Unreleased]\n\n```\n## [1.1.0] - 2026-01-02\n```\n\n## [1.1.0] - 2026-01-02\n", version: v11,
			want: "## [Unreleased]\n\n```\n## [1.1.0] - 2026-01-02\n```\n\n## [1.1.0] - 2026-01-02 [YANKED]\n"},
		{name: crlfName, source: "## [1.1.0] - 2026-01-02\r\n\r\n- a\r\n", version: v11,
			want: "## [1.1.0] - 2026-01-02 [YANKED]\r\n\r\n- a\r\n"},
		{name: noFinalNewline, source: "## [1.1.0] - 2026-01-02", version: v11,
			want: "## [1.1.0] - 2026-01-02 [YANKED]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Yank([]byte(tt.source), tt.version)
			if err != nil || string(got) != tt.want {
				t.Fatalf("Yank = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestYank_errors(t *testing.T) {
	tests := []struct{ name, source, version, want string }{
		{name: "no such release", source: "## [1.1.0] - 2026-01-02\n", version: v1, want: `there is no release "1.0.0"`},
		{name: "already yanked", source: "## [1.1.0] - 2026-01-02 [YANKED]\n", version: v11, want: "release 1.1.0 is already yanked"},
		{name: "a heading without a date", source: "## [1.1.0]\n", version: v11, want: `"## [1.1.0]" is not a valid release heading`},
		{name: "Unreleased", source: oneAddedFile, version: "unreleased", want: `"## [Unreleased]" is not a valid release heading`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Yank([]byte(tt.source), tt.version); err == nil || err.Error() != tt.want {
				t.Fatalf("Yank = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}
