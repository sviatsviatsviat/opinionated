// Package add implements changelog add.
package add

import (
	"fmt"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd adds an entry.
type Cmd struct {
	Deps `kong:"-"`

	Kind  string `arg:"" enum:"added,changed,deprecated,removed,fixed,security" help:"added, changed, deprecated, removed, fixed or security"`
	Entry string `arg:"" help:"one line of text without a list marker; - reads it from stdin"`
}

// Run adds the entry and prints it with its number.
func (c Cmd) Run() error {
	var line string
	err := c.ChangeEntry(c.Entry, func(source []byte, entry string) ([]byte, error) {
		changed, n, err := core.Add(source, c.Kind, entry)
		if err != nil {
			return nil, err
		}
		line, err = core.Summary(changed, c.Kind, n)
		return changed, err
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(c.Stdout, line)
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Add the entry as the last one of its kind under Unreleased, with the list marker of that kind, and print it with its number, such as "added 3: text", cut to one line.

A missing kind is created in the canonical order, and a missing Unreleased section before the first section. Pass - as the entry to read it from stdin, which avoids shell quoting of backticks. The entry is trimmed and must be one line that does not start with a list marker. An entry already under that kind of Unreleased is refused, naming it.`
}
