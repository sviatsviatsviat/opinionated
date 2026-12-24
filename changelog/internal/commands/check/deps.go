package check

import "io"

// Changelog is the file to check.
type Changelog interface {
	Path() string
	Read() ([]byte, error)
}

// Deps are what Cmd needs from outside.
type Deps struct {
	Changelog Changelog
	Stdout    io.Writer
	// Fail makes the program exit with 1.
	Fail func()
}
