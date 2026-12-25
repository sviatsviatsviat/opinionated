// Package remove implements changelog remove.
package remove

import (
	"fmt"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd removes an entry.
type Cmd struct {
	Deps `kong:"-"`

	Kind   string  `arg:"" enum:"added,changed,deprecated,removed,fixed,security" help:"added, changed, deprecated, removed, fixed or security"`
	N      int     `arg:"" name:"n" help:"number of the entry, as show prints it"`
	Expect *string `help:"text the entry must contain, or nothing is removed; required"`
}

// Run removes the entry and prints the one that is gone.
func (c Cmd) Run() error {
	var line string
	err := c.Changelog.Change(core.Guarded(c.Kind, c.N, c.Expect, func(source []byte) ([]byte, error) {
		removed, err := core.Remove(source, c.Kind, c.N)
		if err != nil {
			return nil, err
		}
		line, err = core.Summary(source, c.Kind, c.N)
		return removed, err
	}))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(c.Stdout, "removed %s\n", line)
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Remove entry n of a kind under Unreleased. The heading of the kind goes with its last entry, unless other content is under it. Numbers shift after a removal, so --expect is required: text the entry must contain, as written in the file, or nothing is removed and the error shows the entry the number names now. The removed entry is printed with its number, such as "removed fixed 2: text", cut to one line.

Only Unreleased can be edited.`
}
