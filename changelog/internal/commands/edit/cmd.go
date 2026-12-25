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
		return c.Changelog.Change(func(source []byte) ([]byte, error) {
			return core.Edit(source, c.Kind, c.N, entry)
		})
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
	return c.Changelog.Change(func(source []byte) ([]byte, error) {
		return core.Replace(source, c.Kind, c.N, old, with)
	})
}

func trimLineEnd(s string) string {
	// A here-document adds the line break that ends stdin.
	return strings.TrimSuffix(strings.TrimSuffix(s, "\n"), "\r")
}

const help = `Revise entry n of a kind under Unreleased: replace only a part of it with --replace and --with, or all of its text with <entry>, the continuation lines and nested content with it. The list marker stays.

--replace is the way to revise an entry; send the whole entry only when most of it changes. The --replace text must occur exactly once in the entry, as written in the file, or nothing is changed and the error says how often it was found. An empty --with deletes the text. Each of --replace, --with and the entry can be -, to read it from stdin, which avoids shell quoting of backticks; only one of them can be.

    changelog edit added 3 --replace 'old words' --with 'new words'

Only Unreleased can be edited. The result follows the rules of add.`

// Help returns the long help.
func (Cmd) Help() string { return help }
