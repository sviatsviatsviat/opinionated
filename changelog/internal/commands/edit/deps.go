package edit

import "io"

// Changelog is the file to change.
type Changelog interface {
	Change(edit func(source []byte) ([]byte, error)) error
}

// Deps are what Cmd needs from outside.
type Deps struct {
	// Changelog is the file to change.
	Changelog Changelog
	// Text returns arg, or the text of stdin when arg is "-".
	Text func(arg string) (string, error)
	// Stdout receives the entry as it is now.
	Stdout io.Writer
}
