package doctor

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Deps are what Cmd needs from outside.
type Deps struct {
	// Read returns the entries of the directory of the records.
	Read func() ([]core.File, error)
	// Path returns the path of an entry, the directory itself for "".
	Path   func(name string) string
	Stdout io.Writer
	// LookPath finds a command on PATH.
	LookPath func(command string) (string, error)
	// CheckPlugin returns the version of the Claude Code plugin, or an error that
	// tells how to fix the setup.
	CheckPlugin func() (version string, err error)
	// Fail makes the program exit with 1.
	Fail func()
}
