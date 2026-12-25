package core

// Finding is a problem of the records. Name is the file it concerns, empty for
// the directory. Line is 0 when the problem has no place in the text.
type Finding struct {
	Name    string
	Line    int
	Message string
}
