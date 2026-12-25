package core

import "github.com/Masterminds/semver/v3"

// IsOlder reports whether the SemVer version is older than the other. A version that is not SemVer counts as older.
func IsOlder(version, than string) bool {
	older, err := semver.StrictNewVersion(version)
	if err != nil {
		return true
	}
	newer, err := semver.StrictNewVersion(than)
	return err != nil || older.LessThan(newer)
}
