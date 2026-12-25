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
	Entry   *int   `help:"only entry n of --kind, as numbered by show"`
	Raw     bool   `help:"keep the list markers as written; with --entry, print the text without the marker"`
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
	if c.Entry != nil {
		return c.printEntry(source, section)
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

func (c Cmd) printEntry(source []byte, section core.Section) error {
	if c.Kind == "" {
		return fmt.Errorf("--entry needs --kind, as entries are numbered in every kind")
	}
	_, entry, err := section.Entry(c.Kind, *c.Entry)
	if err != nil {
		return err
	}
	if c.Raw {
		_, err = fmt.Fprintln(c.Stdout, entry.Text(source))
	} else {
		_, err = fmt.Fprintf(c.Stdout, "%d. %s\n", entry.Number, entry.Text(source))
	}
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print the body of a section without its heading and trailing link definitions.

Each entry's list marker is replaced with its number, 1., 2., restarting in every kind, so that an entry can be named by number. --raw prints the body as written, for release notes. --kind prints only the ### heading of that kind and what is under it; with --entry, only that entry, numbered, or with --raw its text without the marker, which edit reads from stdin. With --entry, a number or kind that does not exist is an error; without it an empty section or an absent kind prints nothing. An absent section is an error.`
}
