package core

// Kind is an h3 heading of a section, such as "Added", with the entries below it.
type Kind struct {
	Name                string
	Line                int
	Entries             []Entry
	start, headEnd, end int
}

// Entry is a top-level item of an unordered list below a kind. Number counts through all its lists, Offset is its marker, End the offset after its last byte.
type Entry struct {
	Number int
	Offset int
	End    int
}
