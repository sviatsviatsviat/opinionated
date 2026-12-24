package core

// Kind is an h3 heading of a section, such as "Added", with the entries below it.
type Kind struct {
	Name                string
	Line                int
	Entries             []Entry
	start, headEnd, end int
}
