// Package check implements adr check.
package check

import (
	"errors"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Cmd checks the records, and compares them with a base.
type Cmd struct {
	Deps `kong:"-"`

	Mode string `arg:"" optional:"" enum:",git" default:"" help:"git also warns of the records that the branch changed or deleted since <base>"`
	Base string `arg:"" optional:"" help:"the branch or commit to compare with, such as origin/main; required by git"`
}

// Run prints each problem, then, for git, warns of each record that the branch changed.
func (c Cmd) Run() error {
	if c.Mode != "git" {
		if c.Base != "" {
			return errors.New("a base is for git only, as in: adr check git origin/main")
		}
		return report(c.Deps)
	}
	if c.Base == "" {
		return errors.New("git needs a base to compare with, as in: adr check git origin/main")
	}
	changes, err := c.Changed(c.Base)
	if err != nil {
		return err
	}
	if err := report(c.Deps); err != nil {
		return err
	}
	var warnings strings.Builder
	for _, change := range core.AcceptedChanges(changes) {
		fmt.Fprintf(&warnings, "adr: warning: %s\n", change.Warning(c.Path(change.Name)))
	}
	_, err = fmt.Fprint(c.Stderr, warnings.String())
	return err
}

func report(d Deps) error {
	files, err := d.Read()
	if err != nil {
		return err
	}
	var report strings.Builder
	for _, f := range core.ParseRecords(files).Check() {
		switch {
		case f.Line > 0:
			fmt.Fprintf(&report, "%s:%d: %s\n", d.Path(f.Name), f.Line, f.Message)
		default:
			fmt.Fprintf(&report, "%s: %s\n", d.Path(f.Name), f.Message)
		}
	}
	if report.Len() > 0 {
		d.Fail()
	}
	_, err = fmt.Fprint(d.Stdout, report.String())
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print each problem as <file>:<line>: <problem>, and exit 1 when there is any. A problem of a file name or of the numbering has no line, and one of the whole record is on line 1. Print nothing when all is right or there are no records. adr check needs no git; adr check git <base> does the same and also compares the records with a base.

The records are the files of --dir, named NNNN-title-with-dashes.md, numbered from 0001 without a gap or a repeat. Each has a # title and, in this order, the sections ## Context and Problem Statement, ## Considered Options, ## Decision Outcome and ## Pros and Cons of the Options: at least two considered options, each with a ### part under the pros and cons that has a "Good, because" and a "Bad, because" argument, and a Chosen option: "<option>", because <why> outcome. A record has no unfilled placeholder, no reference to a record that does not exist and no reference to source code.

A line of its own under the title, Supersedes ADR-0002, says that the record replaces an older one; it must name an older record. The same words in a sentence count for nothing.

check git <base> does the same and also warns of each record that <base> holds and the branch changed or deleted, uncommitted changes included. A warning goes to stderr as adr: warning: <file>: <what happened> and does not change the exit code. A record that the branch adds is a draft and is not reported, and neither is what others merged into <base> since the branch left it, since the branch is compared with the commit where it left <base>.

<base> is required by git; adr guesses none. An unknown <base>, a clone without the history up to the merge base (use fetch-depth: 0 in CI), a directory outside a git repository and a missing git are errors with exit 1. The git command is: git diff --name-status --no-renames -z --relative --merge-base --end-of-options <base> -- <dir>, run from the nearest existing directory of <dir>.`
}
