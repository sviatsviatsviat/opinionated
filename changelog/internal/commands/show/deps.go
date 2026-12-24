package show

import "io"

// Changelog is the file to show.
type Changelog interface {
	Path() string
	Read() ([]byte, error)
}

// Deps are what Cmd needs from outside.
type Deps struct {
	Changelog Changelog
	Stdout    io.Writer
}
