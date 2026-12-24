package doctor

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
	// LookPath finds a command on PATH.
	LookPath func(command string) (string, error)
	// CheckPlugin returns the version of the Claude Code plugin, or an error that
	// tells how to fix the setup.
	CheckPlugin func() (version string, err error)
	// Fail makes the program exit with 1.
	Fail func()
}
