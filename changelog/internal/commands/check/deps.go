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
	// NpmVersion returns the path of the package.json next to the changelog and
	// the version it has.
	NpmVersion func() (path, version string, err error)
	// Fail makes the program exit with 1.
	Fail func()
}
