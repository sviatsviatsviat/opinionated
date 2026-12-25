package add

import "io"

// Deps are what Cmd needs from outside.
type Deps struct {
	// ChangeEntry changes the changelog with edit, whose entry is arg, or the text of stdin when arg is "-".
	ChangeEntry func(arg string, edit func(source []byte, entry string) ([]byte, error)) error
	Stdout      io.Writer
}
