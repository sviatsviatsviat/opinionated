// Package search implements adr search.
package search

import (
	"errors"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Cmd finds sections of records.
type Cmd struct {
	Deps `kong:"-"`

	Query []string `arg:"" help:"words to look for"`
	Limit int      `default:"10" help:"most sections to print, at least 1"`
}

// Run prints the matches.
func (c Cmd) Run() error {
	if c.Limit < 1 {
		return errors.New("--limit must be at least 1")
	}
	files, err := c.Read()
	if err != nil {
		return err
	}
	matches, err := core.ParseRecords(files).Search(strings.Join(c.Query, " "))
	if err != nil {
		return err
	}
	var lines strings.Builder
	for _, m := range matches[:min(len(matches), c.Limit)] {
		fmt.Fprintf(&lines, "%04d %s: %s\n", m.Number, m.Section, m.Title)
	}
	_, err = fmt.Fprint(c.Stdout, lines.String())
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print the sections of the records that match the words, best first, as <number> <section>: <title>, with the names that show --section takes, so that adr show 0002 --section=consequences follows from a line. The title of a record is matched with its outcome, or with its first section when it has no outcome; a record without a title is printed by its file name, and a record that lacks a section has no line for it.

Matching ignores case, stop words and word endings, and rarer words rank higher. A query word that no section has matches its nearest spellings instead, within one edit for words of 4 to 6 letters and two for 7 or more, where swapping neighbouring letters is one edit; a word with a digit always matches exactly. Equal matches are in the order of the records. Files that are not named NNNN-title-with-dashes.md are left out, and a record with problems is searched as far as it can be read; check reports them. A number that two files have is printed for both, and show then fails on it. No match prints nothing and exits 0; a query without searchable words is an error.`
}
