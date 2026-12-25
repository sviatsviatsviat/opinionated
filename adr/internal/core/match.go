package core

// Match is a section of a record that answers a query.
type Match struct {
	Number  int
	Section SectionName
	// Title is the title of the record, or the name of its file when it has none.
	Title string
}
