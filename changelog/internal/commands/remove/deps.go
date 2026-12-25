package remove

import "io"

// Changelog is the file to change.
type Changelog interface {
	Change(edit func(source []byte) ([]byte, error)) error
}

// Deps are what Cmd needs from outside.
type Deps struct {
	Changelog Changelog
	// Stdout receives the entry that is gone.
	Stdout io.Writer
}
