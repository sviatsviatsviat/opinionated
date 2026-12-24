package release

import "time"

// Changelog is the file to change.
type Changelog interface {
	Change(edit func(source []byte) ([]byte, error)) error
}

// Deps are what Cmd needs from outside.
type Deps struct {
	Changelog Changelog
	Now       func() time.Time
}
