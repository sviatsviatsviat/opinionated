package keepachangelog

// Kind is an h3 heading of a section, such as "Added", with the entries below it.
type Kind struct {
	Name    string
	Line    int
	Entries []Entry
}

// Entry is a top-level item of an unordered list below a kind; Number counts from 1 through all its lists, Offset is its list marker.
type Entry struct {
	Number int
	Offset int
}
