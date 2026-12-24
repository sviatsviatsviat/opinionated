// Package edit implements changelog edit.
package edit

import "github.com/sviatsviatsviat/opinionated/changelog/internal/core"

// Cmd replaces the text of an entry.
type Cmd struct {
	Deps `kong:"-"`

	Kind  string `arg:"" enum:"added,changed,deprecated,removed,fixed,security" help:"added, changed, deprecated, removed, fixed or security"`
	N     int    `arg:"" name:"n" help:"number of the entry, as show prints it"`
	Entry string `arg:"" help:"the new text, one line without a list marker; - reads it from stdin"`
}

// Run replaces the text.
func (c Cmd) Run() error {
	return c.ChangeEntry(c.Entry, func(source []byte, entry string) ([]byte, error) {
		return core.Edit(source, c.Kind, c.N, entry)
	})
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Replace the text of entry n of a kind under Unreleased, the continuation lines and nested content with it. The list marker stays.

Only Unreleased can be edited. The entry follows the rules of add.`
}
