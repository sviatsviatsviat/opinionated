// Package check implements adr check.
package check

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Cmd checks the records.
type Cmd struct {
	Deps `kong:"-"`
}

// Run prints each problem.
func (c Cmd) Run() error {
	files, err := c.Read()
	if err != nil {
		return err
	}
	var report strings.Builder
	for _, f := range core.ParseRecords(files).Check() {
		switch {
		case f.Line > 0:
			fmt.Fprintf(&report, "%s:%d: %s\n", c.Path(f.Name), f.Line, f.Message)
		default:
			fmt.Fprintf(&report, "%s: %s\n", c.Path(f.Name), f.Message)
		}
	}
	if report.Len() > 0 {
		c.Fail()
	}
	_, err = fmt.Fprint(c.Stdout, report.String())
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print each problem as <file>:<line>: <problem>, and exit 1 when there is any. A problem of a file name or of the numbering has no line, and one of the whole record is on line 1. Print nothing when all is right or there are no records.

The records are the files of --dir, named NNNN-title-with-dashes.md, numbered from 0001 without a gap or a repeat. Each has a # title and, in this order, the sections ## Context and Problem Statement, ## Considered Options, ## Decision Outcome and ## Pros and Cons of the Options: at least two considered options, each with a ### part under the pros and cons that has a "Good, because" and a "Bad, because" argument, and a Chosen option: "<option>", because <why> outcome. A record has no unfilled placeholder, no reference to a record that does not exist and no reference to source code.

A line of its own under the title, Supersedes ADR-0002, says that the record replaces an older one; it must name an older record. The same words in a sentence count for nothing.`
}
