package core

// File is a file in the directory of the records.
type File struct {
	Name string
	// Regular is false for a directory, a link and anything else that is not a file.
	Regular bool
	Data    []byte
}
