package search

import "io"

// Changelog is the file to search.
type Changelog interface {
	Read() ([]byte, error)
}

// Deps are what Cmd needs from outside.
type Deps struct {
	Changelog Changelog
	Stdout    io.Writer
}
