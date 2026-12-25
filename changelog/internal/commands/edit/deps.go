package edit

// Changelog is the file to change.
type Changelog interface {
	Change(edit func(source []byte) ([]byte, error)) error
}

// Deps are what Cmd needs from outside.
type Deps struct {
	// Changelog is the file to change.
	Changelog Changelog
	// Text returns arg, or the text of stdin when arg is "-".
	Text func(arg string) (string, error)
	// Report prints the entry as it is now, and the warning about a long entry when there is one.
	Report func(line, warning string) error
}
