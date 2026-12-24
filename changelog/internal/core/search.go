package core

import (
	"strings"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core/rank"
)

// Match is an entry that answers a query.
type Match struct {
	Section, Kind string
	Number        int
	Text          string
}

// Search returns the entries that match the words of query, best first, of one kind unless kind is "".
func Search(source []byte, query, kind string) ([]Match, error) {
	var entries []Match
	var texts []string
	for _, section := range Parse(source).Sections {
		for _, k := range section.Kinds {
			if kind != "" && !strings.EqualFold(k.Name, kind) {
				continue
			}
			for _, e := range k.Entries {
				entries = append(entries, Match{Section: section.Label, Kind: k.Name, Number: e.Number, Text: e.Text(source)})
				texts = append(texts, e.Text(source))
			}
		}
	}
	ranked, err := rank.Rank(query, texts)
	if err != nil {
		return nil, err
	}
	var matches []Match
	for _, i := range ranked {
		matches = append(matches, entries[i])
	}
	return matches, nil
}
