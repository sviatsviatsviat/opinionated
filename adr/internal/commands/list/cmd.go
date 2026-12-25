// Package list implements adr list.
package list

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Cmd lists the records.
type Cmd struct {
	Deps `kong:"-"`
}

// Run prints a line for each record.
func (c Cmd) Run() error {
	files, err := c.Read()
	if err != nil {
		return err
	}
	records := core.ParseRecords(files)
	var lines strings.Builder
	for _, r := range records.All() {
		fmt.Fprintf(&lines, "%04d\t%s\t%s", r.Number, r.Title, c.Path(r.Name))
		if by := records.SupersededBy(r.Number); len(by) > 0 {
			fmt.Fprintf(&lines, "\tsuperseded by %s", core.Numbers(by))
		}
		lines.WriteByte('\n')
	}
	_, err = fmt.Fprint(c.Stdout, lines.String())
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print a line for each record, by number: the number, the title, the path and, where a newer record says it replaces this one, "superseded by 0005", separated by tabs. Files that are not named NNNN-title-with-dashes.md are left out, and a record with problems is listed with what can be read of it; check reports them. A number that two files have is listed twice.`
}
