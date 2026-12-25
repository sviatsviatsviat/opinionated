// Package remove implements changelog remove.
package remove

import (
	"fmt"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd removes an entry.
type Cmd struct {
	Deps `kong:"-"`

	Hash string `arg:"" name:"hash" help:"hash of the entry, as show prints it"`
}

// Run removes the entry and prints the one that is gone.
func (c Cmd) Run() error {
	var line string
	err := c.Changelog.Change(func(source []byte) ([]byte, error) {
		var err error
		if line, err = core.Summary(source, c.Hash); err != nil {
			return nil, err
		}
		return core.Remove(source, c.Hash)
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(c.Stdout, "removed %s\n", line)
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Remove the entry with the hash under Unreleased, the heading of its kind with the last one unless other content is under it. The hash is the five letters show, search, add and edit print, and stays with the entry until it is edited, so it names the same entry after others are removed. An unknown or ambiguous hash is an error that changes nothing. The removed entry is printed as "removed fixed kbtqs: text", cut to one line.

Only Unreleased can be edited.`
}
