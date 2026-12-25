// Package newcmd implements adr new.
package newcmd

import (
	"fmt"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Cmd creates a record.
type Cmd struct {
	Deps `kong:"-"`

	Title      string `arg:"" help:"title of the decision"`
	Supersedes string `help:"number of the older record that this one replaces, such as 2, 0002 or ADR-0002"`
}

// Run writes the next record and prints its path.
func (c Cmd) Run() error {
	files, err := c.Read()
	if err != nil {
		return err
	}
	supersedes := 0
	if c.Supersedes != "" {
		if supersedes, err = core.ParseNumber(c.Supersedes); err != nil {
			return err
		}
	}
	file, err := core.ParseRecords(files).New(c.Template, c.Title, supersedes)
	if err != nil {
		return err
	}
	if err := c.Create(file.Name, file.Data); err != nil {
		return err
	}
	_, err = fmt.Fprintln(c.Stdout, c.Path(file.Name))
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Create the next numbered record from the template, and the directory when it does not exist, and print its path. The number is one above the highest in the directory, from 0001. The file is named after the ASCII letters and digits of the title, in lower case; a title with none is an error. An existing file is never overwritten.

--supersedes writes the line "Supersedes ADR-NNNN" under the title, and fails when the directory has no such record. Write the text of the record in the file; check finds what is missing.`
}
