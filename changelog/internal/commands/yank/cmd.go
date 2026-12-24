// Package yank implements changelog yank.
package yank

import "github.com/sviatsviatsviat/opinionated/changelog/internal/core"

// Cmd marks a release as withdrawn.
type Cmd struct {
	Deps `kong:"-"`

	Version string `arg:"" help:"release to mark, ignoring case and a leading v"`
}

// Run marks the heading of the release.
func (c Cmd) Run() error {
	return c.Changelog.Change(func(source []byte) ([]byte, error) {
		return core.Yank(source, c.Version)
	})
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Add " [YANKED]" after the date in the heading of a release, which marks it as withdrawn. Its entries stay.

A missing or already yanked release and a heading that is not a valid release heading are errors. Unpublishing the release is not done for you.`
}
