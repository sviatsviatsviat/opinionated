// Package check implements changelog check.
package check

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd checks the format.
type Cmd struct {
	Deps `kong:"-"`
}

// Run prints each problem.
func (c Cmd) Run() error {
	source, err := c.Changelog.Read()
	if err != nil {
		return err
	}
	var report strings.Builder
	for _, f := range core.Check(core.Parse(source)) {
		fmt.Fprintf(&report, "%s:%d: %s\n", c.Changelog.Path(), f.Line, f.Message)
	}
	if report.Len() > 0 {
		c.Fail()
	}
	_, err = fmt.Fprint(c.Stdout, report.String())
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print each problem as <file>:<line>: <problem>, and exit 1 when there is any.

The first section must be "## [Unreleased]". Every other must be "## [X.Y.Z] - YYYY-MM-DD", followed by " [YANKED]" when the release was withdrawn, with the v prefix of the oldest release on all of them, have an entry and be older than the section above it. Each ### must be one of Added, Changed, Deprecated, Removed, Fixed and Security, once in a section.`
}
