package newcmd

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

// Deps are what Cmd needs from outside.
type Deps struct {
	// Read returns the entries of the directory of the records.
	Read func() ([]core.File, error)
	// Create writes a file that does not exist yet, and the directory.
	Create func(name string, data []byte) error
	// Path returns the path of an entry, the directory itself for "".
	Path func(name string) string
	// Template is the text of a record that is not filled in.
	Template string
	Stdout   io.Writer
}
