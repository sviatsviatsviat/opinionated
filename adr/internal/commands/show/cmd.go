// Package show implements adr show.
package show

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Cmd prints a record.
type Cmd struct {
	Deps `kong:"-"`

	Number  string  `arg:"" help:"number of the record: 2, 0002 or ADR-0002"`
	Section *string `xor:"view" help:"only these sections, separated by commas"`
	Full    bool    `xor:"view" help:"the whole record"`
}

// Run prints the record.
func (c Cmd) Run() error {
	number, err := core.ParseNumber(c.Number)
	if err != nil {
		return err
	}
	var sections []core.SectionName
	if c.Section != nil {
		var err error
		if sections, err = core.ParseSectionNames(*c.Section); err != nil {
			return err
		}
	}
	files, err := c.Read()
	if err != nil {
		return err
	}
	text, err := core.ParseRecords(files).Show(number, core.View{Sections: sections, Full: c.Full})
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(c.Stdout, text)
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	names := core.SectionNames()
	words := make([]string, len(names))
	for i, name := range names {
		words[i] = string(name)
	}
	return fmt.Sprintf(`Print the record as written in the file. By default that is its title, "superseded by 0005" where a newer record replaces it, and its Decision Outcome with the consequences, without the context, the options and their arguments.

--section prints only the sections you name, separated by commas: %s. Here options is the list of considered options and arguments the pros and cons of each. --section begins with the "superseded by" line where it applies. --full prints the file as written, with the "superseded by" line under the title where it applies, or on top when the record has no title. A record that lacks a section you asked for, and two files with the same number, are errors.`, strings.Join(words, ", "))
}
