// Package check implements changelog check.
package check

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd checks the format, and the version of a package.
type Cmd struct {
	Deps `kong:"-"`

	Package string `arg:"" optional:"" enum:",npm" default:"" help:"npm compares the version in package.json too"`
}

// Run prints each problem.
func (c Cmd) Run() error {
	source, err := c.Changelog.Read()
	if err != nil {
		return err
	}
	changelog := core.Parse(source)
	var report strings.Builder
	for _, f := range core.Check(changelog) {
		fmt.Fprintf(&report, "%s:%d: %s\n", c.Changelog.Path(), f.Line, f.Message)
	}
	if c.Package == "npm" {
		path, version, err := c.NpmVersion()
		if err != nil {
			return err
		}
		if problem := core.CheckVersion(changelog, version); problem != "" {
			fmt.Fprintf(&report, "%s: %s\n", path, problem)
		}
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

The first section must be "## [Unreleased]". Every other must be "## [X.Y.Z] - YYYY-MM-DD", followed by " [YANKED]" when the release was withdrawn, with the v prefix of the oldest release on all of them, have an entry and be older than the section above it. Each ### must be one of Added, Changed, Deprecated, Removed, Fixed and Security, once in a section. Under Unreleased, an entry must not repeat another of its kind.

check npm also reports when the version in the package.json next to the changelog is not that of the newest release, as <path of package.json>: <problem>. Before the first release there is nothing to compare.`
}
