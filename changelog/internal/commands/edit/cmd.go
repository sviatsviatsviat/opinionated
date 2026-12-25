// Package edit implements changelog edit.
package edit

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd replaces the text of an entry, or a part of it.
type Cmd struct {
	Deps `kong:"-"`

	Kind    string  `arg:"" enum:"added,changed,deprecated,removed,fixed,security" help:"added, changed, deprecated, removed, fixed or security"`
	N       int     `arg:"" name:"n" help:"number of the entry, as show prints it"`
	Entry   *string `arg:"" optional:"" help:"the new text, one line without a list marker; - reads it from stdin"`
	Replace *string `and:"part" help:"text that occurs once in the entry, to replace with --with; - reads it from stdin"`
	With    *string `and:"part" help:"the text to put in place of --replace, empty to delete it; - reads it from stdin"`
	Expect  *string `help:"text the entry must contain, or nothing changes; required"`
}

// Run replaces the text.
func (c Cmd) Run() error {
	switch {
	case c.Replace != nil && c.Entry != nil:
		return fmt.Errorf("give <entry> or --replace with --with, not both")
	case c.Replace == nil && c.Entry == nil:
		return fmt.Errorf("expected <entry> or --replace with --with")
	case c.Entry != nil:
		entry, err := c.Text(*c.Entry)
		if err != nil {
			return err
		}
		return c.change(func(source []byte) ([]byte, error) { return core.Edit(source, c.Kind, c.N, entry) })
	case *c.Replace == "-" && *c.With == "-":
		return fmt.Errorf("--replace and --with cannot both read stdin")
	}
	old, err := c.Text(*c.Replace)
	if err != nil {
		return err
	}
	with, err := c.Text(*c.With)
	if err != nil {
		return err
	}
	if *c.Replace == "-" {
		old = trimLineEnd(old)
	}
	if *c.With == "-" {
		with = trimLineEnd(with)
	}
	return c.change(func(source []byte) ([]byte, error) { return core.Replace(source, c.Kind, c.N, old, with) })
}

func (c Cmd) change(edit func(source []byte) ([]byte, error)) error {
	var line, warning string
	err := c.Changelog.Change(core.Guarded(c.Kind, c.N, c.Expect, func(source []byte) ([]byte, error) {
		changed, err := edit(source)
		if err != nil {
			return nil, err
		}
		line, warning, err = core.Written(changed, c.Kind, c.N)
		return changed, err
	}))
	if err != nil {
		return err
	}
	return c.Report(line, warning)
}

func trimLineEnd(s string) string {
	// A here-document adds the line break that ends stdin.
	return strings.TrimSuffix(strings.TrimSuffix(s, "\n"), "\r")
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Revise entry n of a kind under Unreleased. --replace with --with changes only a part of it and is the way to revise an entry; <entry> replaces all of its text, continuation lines and nested content with it, for when most of it changes. The list marker stays.

The --replace text must occur exactly once in the entry as written in the file, or nothing changes and the error says how often it was found. An empty --with deletes it. Numbers shift after a removal, so --expect is required: text the entry must contain, as written in the file, or nothing changes and the error shows the entry the number names now. The entry, --replace and --with can be -, to read it from stdin, but only one of them. Only Unreleased can be edited. The result follows the rules of add, and is printed with its number, such as "added 3: text", cut to one line. A result over 400 characters is written with a warning on stderr that advises to split it.`
}
