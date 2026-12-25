package check

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Deps are what the commands need from outside.
type Deps struct {
	// Read returns the entries of the directory of the records.
	Read func() ([]core.File, error)
	// Path returns the path of an entry, the directory itself for "".
	Path   func(name string) string
	Stdout io.Writer
	Stderr io.Writer
	// Changed returns the files of the directory that the branch changed or
	// deleted since it left base.
	Changed func(base string) ([]core.Change, error)
	// Fail makes the program exit with 1.
	Fail func()
}
