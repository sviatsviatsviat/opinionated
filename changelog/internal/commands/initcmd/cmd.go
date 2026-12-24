// Package initcmd implements changelog init.
package initcmd

import "github.com/sviatsviatsviat/opinionated/changelog/internal/core"

// Cmd creates the changelog.
type Cmd struct {
	Deps `kong:"-"`
}

// Run creates the changelog.
func (c Cmd) Run() error {
	return c.Changelog.Create([]byte(core.Init()))
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Create the changelog with a header and an empty ## [Unreleased] section. An existing file, whatever it holds, is an error and stays as it is.`
}
