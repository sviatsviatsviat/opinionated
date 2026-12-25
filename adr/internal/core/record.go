package core

// Record is one decision record, read by the one parser. Every offset points
// into the source of the file, as written.
type Record struct {
	// Number is the one in the name of the file.
	Number int
	// Name is the name of the file.
	Name string
	// Title is the text of the # heading that opens the record, empty when it has none.
	Title string
	// Supersedes holds the lines under the title that say "Supersedes ADR-0002".
	Supersedes []Mention
	// Sections are those that the record has, in the order of the file.
	Sections []Section

	source               []byte
	titleStart, titleEnd int
	noHTML               []byte
	noCode               []byte
	items                []item
	arguments            []argument
}

// Mention is a number of a record that a line of this one names.
type Mention struct {
	Number int
	Line   int
}

// Section is a part of a record, from its heading to the next of its level or above.
type Section struct {
	Name SectionName
	Line int
	// Start is the offset of the heading line and End that of the end of the last line of the section, without its blank lines.
	Start, End int
}

type item struct {
	text   string
	line   int
	offset int
}

type argument struct {
	title string
	line  int
	items []item
}
