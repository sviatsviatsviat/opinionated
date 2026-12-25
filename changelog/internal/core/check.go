package core

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
)

// Finding is a problem at a line of the changelog.
type Finding struct {
	Line    int
	Message string
}

const unreleased = "[Unreleased]"

var kindNames = []string{"Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"}

var releaseHeading = regexp.MustCompile(`^\[(v?)([^\]]+)\] - (\d{4}-\d{2}-\d{2})( \[YANKED\])?$`)

var versionStart = regexp.MustCompile(`^\[?(v?)\d+\.\d`)

type release struct {
	version *semver.Version
	prefix  string
	yanked  bool
}

// Check reports where the sections do not follow Keep a Changelog, in the order of the file.
func Check(c *Changelog) []Finding {
	var findings []Finding
	if len(c.Sections) == 0 {
		return []Finding{{Line: 1, Message: fmt.Sprintf(`the first section must be "## %s"`, unreleased)}}
	}
	if c.Sections[0].Title != unreleased {
		findings = append(findings, Finding{Line: c.Sections[0].Line, Message: fmt.Sprintf(`the first section must be "## %s"`, unreleased)})
	}
	wantPrefix, pattern := "", "[X.Y.Z] - YYYY-MM-DD"
	if prefix, ok := oldestPrefix(c); ok {
		wantPrefix = prefix
		pattern = fmt.Sprintf("[%sX.Y.Z] - YYYY-MM-DD", wantPrefix)
	}
	var above *semver.Version
	for i, s := range c.Sections {
		findings = append(findings, checkKinds(s)...)
		if i == 0 && s.Title == unreleased {
			findings = append(findings, checkRepeats(s)...)
			continue
		}
		r, ok := parseRelease(s)
		if !ok || r.prefix != wantPrefix {
			findings = append(findings, Finding{Line: s.Line, Message: fmt.Sprintf(`"## %s" must be "## %s"`, s.Title, pattern)})
			continue
		}
		if !s.hasEntries {
			findings = append(findings, Finding{Line: s.Line, Message: fmt.Sprintf("release %s has no entries", r.version.Original())})
		}
		if above != nil && !r.version.LessThan(above) {
			findings = append(findings, Finding{Line: s.Line, Message: fmt.Sprintf("release %s must be older than %s above it", r.version.Original(), above.Original())})
		}
		above = r.version
	}
	slices.SortStableFunc(findings, func(a, b Finding) int { return a.Line - b.Line })
	return findings
}

// CheckVersion tells why the version of a package is not the newest release, or
// "" when it is, or when that release is missing or not valid.
func CheckVersion(c *Changelog, version string) string {
	for _, s := range c.Sections {
		if s.Title == unreleased {
			continue
		}
		newest, ok := parseRelease(s)
		switch {
		case !ok:
			return ""
		case version == "":
			return `has no "version"`
		case version != newest.version.Original():
			return fmt.Sprintf("version %s must equal the newest release %s of the changelog", version, newest.version.Original())
		}
		return ""
	}
	return ""
}

func oldestPrefix(c *Changelog) (string, bool) {
	for _, s := range slices.Backward(c.Sections) {
		if m := versionStart.FindStringSubmatch(s.Title); m != nil {
			return m[1], true
		}
	}
	return "", false
}

func checkKinds(s Section) []Finding {
	var findings []Finding
	for i, kind := range s.Kinds {
		switch {
		case !slices.Contains(kindNames, kind.Name):
			findings = append(findings, Finding{Line: kind.Line, Message: fmt.Sprintf(`"### %s" must be one of %s`, kind.Name, strings.Join(kindNames, ", "))})
		case slices.IndexFunc(s.Kinds, func(k Kind) bool { return k.Name == kind.Name }) != i:
			findings = append(findings, Finding{Line: kind.Line, Message: fmt.Sprintf(`"### %s" appears twice in the section`, kind.Name)})
		}
	}
	return findings
}

func checkRepeats(s Section) []Finding {
	var findings []Finding
	var seen []string
	for _, kind := range s.Kinds {
		for _, e := range kind.Entries {
			if slices.Contains(seen, e.Hash) {
				findings = append(findings, Finding{Line: e.Line, Message: fmt.Sprintf("entry %s under %s has the hash of an earlier entry, so it repeats it or, rarely, collides with it, and neither can be named", e.Hash, kind.Name)})
			}
			seen = append(seen, e.Hash)
		}
	}
	return findings
}

func parseRelease(s Section) (release, bool) {
	m := releaseHeading.FindStringSubmatch(s.Title)
	if m == nil {
		return release{}, false
	}
	version, err := semver.StrictNewVersion(m[2])
	if err != nil {
		return release{}, false
	}
	if _, err := time.Parse(time.DateOnly, m[3]); err != nil {
		return release{}, false
	}
	return release{version: version, prefix: m[1], yanked: m[4] != ""}, true
}
