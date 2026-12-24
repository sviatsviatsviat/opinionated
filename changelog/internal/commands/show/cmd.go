// Package show implements changelog show.
package show

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd prints a section.
type Cmd struct {
	Deps `kong:"-"`

	Version string `arg:"" optional:"" default:"Unreleased" help:"section to print"`
	Kind    string `enum:",added,changed,deprecated,removed,fixed,security" default:"" help:"only this kind: added, changed, deprecated, removed, fixed or security"`
	Raw     bool   `help:"keep the list markers as written"`
}

// Run prints the section.
func (c Cmd) Run() error {
	source, err := c.Changelog.Read()
	if err != nil {
		return err
	}
	section, ok := core.Parse(source).Find(c.Version)
	if !ok {
		return fmt.Errorf("%s has no section %q", c.Changelog.Path(), c.Version)
	}
	parts := []core.Section{section}
	if c.Kind != "" {
		parts = section.Only(c.Kind)
	}
	var bodies []string
	for _, part := range parts {
		if c.Raw {
			bodies = append(bodies, part.Raw(source))
		} else {
			bodies = append(bodies, part.Numbered(source))
		}
	}
	_, err = fmt.Fprint(c.Stdout, strings.Join(bodies, "\n"))
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print the body of a section without its heading and trailing link definitions.

Each entry's list marker is replaced with its number, 1., 2., restarting in every kind, so that an entry can be named by number. --raw prints the body as written, for release notes. --kind prints only the ### heading of that kind and what is under it. An empty section or an absent kind prints nothing; an absent section is an error.`
}
