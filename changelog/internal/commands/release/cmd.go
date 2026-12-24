// Package release implements changelog release.
package release

import "github.com/sviatsviatsviat/opinionated/changelog/internal/core"

// Cmd turns Unreleased into a release.
type Cmd struct {
	Deps `kong:"-"`

	Version string `arg:"" help:"X.Y.Z SemVer version, with the v prefix the oldest release has or has not"`
}

// Run adds the heading of the release.
func (c Cmd) Run() error {
	return c.Changelog.Change(func(source []byte) ([]byte, error) {
		return core.Release(source, c.Version, c.Now())
	})
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Insert "## [<version>] - <today>" under the Unreleased heading, so the entries become that release and an empty Unreleased stays above it.

The version must be newer than the newest release and Unreleased must have entries. The section below Unreleased must have a valid release heading. The link definitions at the end of the file are not updated.`
}
