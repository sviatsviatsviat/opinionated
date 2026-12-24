// Package search implements changelog search.
package search

import (
	"errors"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

// Cmd finds entries.
type Cmd struct {
	Deps `kong:"-"`

	Query []string `arg:"" help:"words to look for"`
	Kind  string   `enum:",added,changed,deprecated,removed,fixed,security" default:"" help:"only this kind: added, changed, deprecated, removed, fixed or security"`
	Limit int      `default:"10" help:"most entries to print, at least 1"`
}

// Run prints the matches.
func (c Cmd) Run() error {
	if c.Limit < 1 {
		return errors.New("--limit must be at least 1")
	}
	source, err := c.Changelog.Read()
	if err != nil {
		return err
	}
	matches, err := core.Search(source, strings.Join(c.Query, " "), c.Kind)
	if err != nil {
		return err
	}
	for _, m := range matches[:min(len(matches), c.Limit)] {
		if _, err := fmt.Fprintf(c.Stdout, "%s %s %d: %s\n", m.Section, m.Kind, m.Number, m.Text); err != nil {
			return err
		}
	}
	return nil
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print the entries under the kinds of all sections that match the words, best first, as <section> <kind> <number>: <text>; the number is the one show prints.

Matching ignores case, stop words and word endings, and rarer words rank higher. A query word that no entry has matches its nearest spellings instead, within one edit for words of 4 to 6 letters and two for 7 or more, where swapping neighbouring letters is one edit; a word with a digit always matches exactly. No match prints nothing and exits 0; a query without searchable words is an error.`
}
