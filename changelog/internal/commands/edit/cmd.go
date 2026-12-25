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

	Hash    string  `arg:"" name:"hash" help:"hash of the entry, as show prints it"`
	Entry   *string `arg:"" optional:"" help:"the new text, one line without a list marker; - reads it from stdin"`
	Replace *string `and:"part" help:"text that occurs once in the entry, to replace with --with; - reads it from stdin"`
	With    *string `and:"part" help:"the text to put in place of --replace, empty to delete it; - reads it from stdin"`
}

// Run replaces the text.
func (c Cmd) Run() error {
	switch {
	case c.Replace != nil && c.Entry != nil:
		// Through change, so that a kind and a number of v0.2.1 are told first.
		return c.change(func([]byte) ([]byte, string, error) {
			return nil, "", fmt.Errorf("give <entry> or --replace with --with, not both")
		})
	case c.Replace == nil && c.Entry == nil:
		return fmt.Errorf("expected <entry> or --replace with --with")
	case c.Entry != nil:
		entry, err := c.Text(*c.Entry)
		if err != nil {
			return err
		}
		return c.change(func(source []byte) ([]byte, string, error) { return core.Edit(source, c.Hash, entry) })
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
	return c.change(func(source []byte) ([]byte, string, error) { return core.Replace(source, c.Hash, old, with) })
}

func (c Cmd) change(edit func(source []byte) ([]byte, string, error)) error {
	var summary, warning string
	err := c.Changelog.Change(func(source []byte) ([]byte, error) {
		if err := core.LegacyReference(source, c.Hash, c.entryText()); err != nil {
			return nil, err
		}
		changed, hash, err := edit(source)
		if err != nil {
			return nil, err
		}
		if summary, warning, err = core.Written(changed, hash); err != nil {
			return nil, err
		}
		return changed, nil
	})
	if err != nil {
		return err
	}
	return c.Report(fmt.Sprintf("edited %s -> %s", c.Hash, summary), warning)
}

func (c Cmd) entryText() string {
	if c.Entry == nil {
		return ""
	}
	return *c.Entry
}

func trimLineEnd(s string) string {
	// A here-document adds the line break that ends stdin.
	return strings.TrimSuffix(strings.TrimSuffix(s, "\n"), "\r")
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Revise the entry with the hash under Unreleased. --replace with --with changes only a part of it and is the way to revise an entry; <entry> replaces all of its text, continuation lines and nested content with it, for when most of it changes. The list marker stays.

The hash is the five letters show, search, add and edit print. A hash names the content of an entry, so it changes with the edit and the old one names nothing; an unknown or ambiguous hash is an error that changes nothing. The --replace text must occur exactly once in the entry as written in the file, or nothing changes and the error says how often it was found. An empty --with deletes it. The entry, --replace and --with can be -, to read it from stdin, but only one of them. Only Unreleased can be edited. The result follows the rules of add, and is printed as "edited <old hash> -> added kbtqs: text", cut to one line. A result over 400 characters is written with a warning on stderr that advises to split it.`
}
