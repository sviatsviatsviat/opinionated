package rank

import (
	"slices"
	"testing"
)

const filler = "other text"

var rankCases = []struct {
	name, query string
	texts       []string
	want        []int
}{
	{name: "word endings", query: "running tests", texts: []string{"Unrelated words here", "The tests ran and runs"}, want: []int{1}},
	{name: "a typo", query: "comit", texts: []string{"other thing", "commit message"}, want: []int{1}},
	{name: "a typo never competes with an exact match", query: "commit", texts: []string{"comit changes", "commit changes"}, want: []int{1}},
	{name: "a near word is not returned when another text has the word", query: "test", texts: []string{"Text labels.", "A long note about test results here"}, want: []int{1}},
	{name: "a long word with a missing letter", query: "configuraion", texts: []string{"Configuration of rules.", filler}, want: []int{0}},
	{name: "a long word with two edits", query: "instalaton", texts: []string{"Installation script.", filler}, want: []int{0}},
	{name: "a shorter word with two edits that are not a swap", query: "mesge", texts: []string{"Message output.", filler}},
	{name: "a swap is one edit", query: "commti", texts: []string{"Commit messages.", filler}, want: []int{0}},
	{name: "a swap in a four-letter word", query: "lnik", texts: []string{"A link", filler}, want: []int{0}},
	{name: "a four-letter word with one edit", query: "tavs", texts: []string{"Tabs open", filler}, want: []int{0}},
	{name: "a three-letter word has no typos", query: "log", texts: []string{"Long lines", filler}},
	{name: "a number has no typos", query: "1234", texts: []string{"User (#1235)", filler}},
	{name: "a code with digits has no typos", query: "ST1021", texts: []string{"Rule ST1020 is enabled.", filler}},
	{name: "only the nearest spelling matches", query: "comands", texts: []string{"Meet demands.", "The new commands print a longer explanation of what they do in the terminal."}, want: []int{1}},
	{name: "a rarer word beats a common one", query: "alpha beta", texts: []string{"beta one", "beta two", "alpha three", "beta four"}, want: []int{2, 0, 1, 3}},
	{name: "short words are not fuzzy", query: "cat", texts: []string{"cot", "bat"}},
	{name: "ties keep the order", query: "fix", texts: []string{"fix apple", "fix pear", "fix plum"}, want: []int{0, 1, 2}},
	{name: "no match", query: "zebra", texts: []string{"apple", "pear"}},
	{name: "no texts", query: "zebra"},
}

func TestRank(t *testing.T) {
	for _, tt := range rankCases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Rank(tt.query, tt.texts)
			if err != nil || !slices.Equal(got, tt.want) {
				t.Fatalf("Rank = %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestRank_noWords(t *testing.T) {
	for _, query := range []string{"", "the and of", "!? --"} {
		t.Run(query, func(t *testing.T) {
			if got, err := Rank(query, []string{"apple"}); err == nil || err.Error() != "the query has no searchable words" {
				t.Fatalf("Rank = %v, %v, want an error", got, err)
			}
		})
	}
}
