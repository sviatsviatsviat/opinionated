// Package rank orders texts by how well they answer a query, tolerating word forms and typos.
package rank

import (
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	edlib "github.com/hbollon/go-edlib"
	"github.com/kljensen/snowball/english"
)

const (
	k1            = 1.2
	b             = 0.75
	minTypoLen    = 4
	longWordLen   = 7
	shortTypoEdit = 1
	longTypoEdit  = 2
)

var word = regexp.MustCompile(`[\pL\pN]+`)

type document struct {
	words, stems []string
}

// Rank returns the indexes of the texts that match the query, best first, and in the order of texts among equals.
func Rank(query string, texts []string) ([]int, error) {
	queryWords := words(query)
	if len(queryWords) == 0 {
		return nil, errors.New("the query has no searchable words")
	}
	docs := make([]document, len(texts))
	total := 0
	for i, text := range texts {
		docs[i].words = words(text)
		for _, w := range docs[i].words {
			docs[i].stems = append(docs[i].stems, english.Stem(w, false))
		}
		total += len(docs[i].words)
	}
	average := max(float64(total)/float64(max(len(texts), 1)), 1)
	scores := make([]float64, len(texts))
	for _, queryWord := range queryWords {
		stem := english.Stem(queryWord, false)
		freq, matching := count(docs, func(d document) int { return occurrences(d.stems, func(s string) bool { return s == stem }) })
		if matching == 0 {
			nearest := nearestTypos(queryWord, docs)
			freq, matching = count(docs, func(d document) int {
				return occurrences(d.words, func(w string) bool { return slices.Contains(nearest, w) })
			})
		}
		idf := math.Log(1 + (float64(len(texts))-matching+0.5)/(matching+0.5))
		for i, d := range docs {
			scores[i] += idf * freq[i] * (k1 + 1) / (freq[i] + k1*(1-b+b*float64(len(d.words))/average))
		}
	}
	var ranked []int
	for i, score := range scores {
		if score > 0 {
			ranked = append(ranked, i)
		}
	}
	slices.SortStableFunc(ranked, func(x, y int) int {
		switch {
		case scores[x] > scores[y]:
			return -1
		case scores[x] < scores[y]:
			return 1
		}
		return 0
	})
	return ranked, nil
}

func count(docs []document, occurrencesIn func(document) int) ([]float64, float64) {
	freq := make([]float64, len(docs))
	matching := 0.0
	for i, d := range docs {
		freq[i] = float64(occurrencesIn(d))
		if freq[i] > 0 {
			matching++
		}
	}
	return freq, matching
}

func occurrences(words []string, matches func(string) bool) int {
	n := 0
	for _, w := range words {
		if matches(w) {
			n++
		}
	}
	return n
}

func words(text string) []string {
	return slices.DeleteFunc(word.FindAllString(strings.ToLower(text), -1), english.IsStopWord)
}

func nearestTypos(queryWord string, docs []document) []string {
	var nearest []string
	closest := typosAllowed(queryWord)
	if closest == 0 {
		return nil
	}
	for _, d := range docs {
		for _, w := range d.words {
			switch distance := edlib.OSADamerauLevenshteinDistance(queryWord, w); {
			case distance < closest:
				nearest, closest = []string{w}, distance
			case distance == closest:
				nearest = append(nearest, w)
			}
		}
	}
	return nearest
}

func typosAllowed(queryWord string) int {
	length := utf8.RuneCountInString(queryWord)
	switch {
	case length < minTypoLen || strings.ContainsFunc(queryWord, unicode.IsNumber):
		return 0
	case length < longWordLen:
		return shortTypoEdit
	}
	return longTypoEdit
}
