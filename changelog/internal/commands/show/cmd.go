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
	Entry   string `help:"only the entry with this hash, as show prints it; its kind is not needed"`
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
	if c.Entry != "" {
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
			bodies = append(bodies, part.Labeled(source))
		}
	}
	_, err = fmt.Fprint(c.Stdout, strings.Join(bodies, "\n"))
	return err
}

func (c Cmd) printEntry(source []byte, section core.Section) error {
	if c.Kind != "" {
		return fmt.Errorf("--entry names its kind, so --kind is not needed")
	}
	_, entry, err := section.Entry(c.Entry)
	if err != nil {
		return err
	}
	if c.Raw {
		_, err = fmt.Fprintln(c.Stdout, entry.Text(source))
	} else {
		_, err = fmt.Fprintf(c.Stdout, "%s: %s\n", entry.Hash, entry.Text(source))
	}
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print the body of a section without its heading and trailing link definitions.

Each entry's list marker is replaced with its hash and a colon, "kbtqs:", five letters made from its kind and text, so that an entry can be named for edit and remove. --raw prints the body as written, for release notes. --kind prints only the ### heading of that kind and what is under it. --entry prints only the entry with that hash, as "kbtqs: text", or with --raw its text without the marker, which edit reads from stdin; a hash that no entry of the section has, or several do, is an error. Without --entry, an empty section or an absent kind prints nothing. An absent section is an error.`
}
