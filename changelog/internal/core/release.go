package core

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
)

// Release inserts the heading of version, dated date, under the Unreleased heading, so that the entries move into it.
func Release(source []byte, version string, date time.Time) ([]byte, error) {
	prefix := ""
	if strings.HasPrefix(version, "v") {
		prefix = "v"
	}
	parsed, err := semver.StrictNewVersion(strings.TrimPrefix(version, prefix))
	if err != nil {
		return nil, fmt.Errorf("version %q is not a SemVer version: %w", version, err)
	}
	changelog := Parse(source)
	section, ok := changelog.Find("unreleased")
	switch {
	case !ok:
		return nil, fmt.Errorf("there is no Unreleased section")
	case !section.hasEntries:
		return nil, fmt.Errorf("there are no entries in Unreleased")
	}
	if want, ok := oldestPrefix(changelog); ok && want != prefix {
		return nil, fmt.Errorf("write the version as %s%s, as the oldest release does", want, parsed.Original())
	}
	at := slices.IndexFunc(changelog.Sections, func(s Section) bool { return s.headStart == section.headStart })
	if below := at + 1; below < len(changelog.Sections) {
		newest, ok := parseRelease(changelog.Sections[below])
		if !ok {
			return nil, fmt.Errorf("the section below Unreleased, %q, is not a valid release heading", fmt.Sprintf("## %s", changelog.Sections[below].Title))
		}
		if !parsed.GreaterThan(newest.version) {
			return nil, fmt.Errorf("version %s must be newer than the newest release %s", parsed.Original(), newest.version.Original())
		}
	}
	nl := newline(source)
	return splice(source, section.start, section.start, fmt.Sprintf("%[1]s%[1]s## [%[2]s] - %[3]s", nl, version, date.Format(time.DateOnly)), nl, 0), nil
}
