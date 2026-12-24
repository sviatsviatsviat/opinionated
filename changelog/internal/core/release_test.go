package core

import (
	"testing"
	"time"
)

var releaseDate = time.Date(2026, time.December, 24, 15, 0, 0, 0, time.Local)

var releaseCases = []struct {
	name, source, version, want string
}{
	{name: "the first release", source: oneAddedFile, version: v1,
		want: "## [Unreleased]\n\n## [1.0.0] - 2026-12-24\n\n### Added\n\n- a\n"},
	{name: "a release with the v prefix above the others", source: "## [Unreleased]\n\n### Fixed\n\n- f\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n\n[Unreleased]: https://example.com\n", version: vv11,
		want: "## [Unreleased]\n\n## [v1.1.0] - 2026-12-24\n\n### Fixed\n\n- f\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n\n[Unreleased]: https://example.com\n"},
	{name: "a pre-release", source: "## [Unreleased]\n\n- loose\n\n## [1.0.0] - 2026-01-02\n\n- d\n", version: "1.1.0-rc.1",
		want: "## [Unreleased]\n\n## [1.1.0-rc.1] - 2026-12-24\n\n- loose\n\n## [1.0.0] - 2026-01-02\n\n- d\n"},
	{name: "a release above a yanked one", source: "## [Unreleased]\n\n- a\n\n## [1.0.0] - 2026-01-02 [YANKED]\n\n- d\n", version: v11,
		want: "## [Unreleased]\n\n## [1.1.0] - 2026-12-24\n\n- a\n\n## [1.0.0] - 2026-01-02 [YANKED]\n\n- d\n"},
	{name: "CRLF and no final newline", source: "## [Unreleased]\r\n\r\n### Added\r\n\r\n- a", version: "0.1.0",
		want: "## [Unreleased]\r\n\r\n## [0.1.0] - 2026-12-24\r\n\r\n### Added\r\n\r\n- a"},
}

func TestRelease(t *testing.T) {
	for _, tt := range releaseCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Release([]byte(tt.source), tt.version, releaseDate)
			if err != nil || string(got) != tt.want {
				t.Fatalf("Release = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestRelease_errors(t *testing.T) {
	const released = "## [Unreleased]\n\n### Added\n\n- a\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n"
	tests := []struct{ name, source, version, want string }{
		{name: "a section below Unreleased that is not a release", source: "## [Unreleased]\n\n### Added\n\n- a\n\n## [2.0.0]\n\n### Added\n\n- d\n\n## [1.0.0] - 2025-01-01\n\n### Added\n\n- e\n", version: "1.1.0",
			want: `the section below Unreleased, "## [2.0.0]", is not a valid release heading`},
		{name: "not SemVer", source: oneAddedFile, version: "1.0", want: `version "1.0" is not a SemVer version: invalid semantic version`},
		{name: "a different v prefix", source: released, version: v11, want: "write the version as v1.1.0, as the oldest release does"},
		{name: "no v prefix wanted", source: "## [Unreleased]\n\n### Added\n\n- a\n\n## [1.0.0] - 2026-01-02\n\n- d\n", version: vv11, want: "write the version as 1.1.0, as the oldest release does"},
		{name: "not newer", source: released, version: "v1.0.0", want: "version 1.0.0 must be newer than the newest release 1.0.0"},
		{name: "older", source: released, version: vv09, want: "version 0.9.0 must be newer than the newest release 1.0.0"},
		{name: "not newer than a yanked release", source: "## [Unreleased]\n\n- a\n\n## [1.1.0] - 2026-01-02 [YANKED]\n\n- d\n", version: v11, want: "version 1.1.0 must be newer than the newest release 1.1.0"},
		{name: "no Unreleased", source: "## [1.0.0] - 2026-01-02\n", version: v11, want: "there is no Unreleased section"},
		{name: "no entries", source: "## [Unreleased]\n\n### Added\n\n-\n", version: v1, want: "there are no entries in Unreleased"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Release([]byte(tt.source), tt.version, releaseDate); err == nil || err.Error() != tt.want {
				t.Fatalf("Release = %q, %v, want error %q", got, err, tt.want)
			}
		})
	}
}
