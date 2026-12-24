// Package show implements changelog show.
package show

import (
	"fmt"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd prints a section.
type Cmd struct {
	Deps `kong:"-"`

	Version string `arg:"" optional:"" default:"Unreleased" help:"section to print"`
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
	body := section.Numbered(source)
	if c.Raw {
		body = section.Raw(source)
	}
	_, err = fmt.Fprint(c.Stdout, body)
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print the body of a section without its heading and trailing link definitions.

Each entry's list marker is replaced with its number, 1., 2., restarting in every kind, so that an entry can be named by number. --raw prints the body as written, for release notes. An empty section prints nothing; an absent one is an error.`
}
