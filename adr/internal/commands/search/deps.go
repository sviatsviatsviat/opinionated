package search

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Deps are what Cmd needs from outside.
type Deps struct {
	// Read returns the entries of the directory of the records.
	Read   func() ([]core.File, error)
	Stdout io.Writer
}
