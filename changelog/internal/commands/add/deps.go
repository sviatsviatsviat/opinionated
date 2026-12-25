package add

// Deps are what Cmd needs from outside.
type Deps struct {
	// ChangeEntry changes the changelog with edit, whose entry is arg, or the text of stdin when arg is "-".
	ChangeEntry func(arg string, edit func(source []byte, entry string) ([]byte, error)) error
	// Report prints the entry as it is now, and the warning about a long entry when there is one.
	Report func(line, warning string) error
}
