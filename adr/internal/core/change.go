package core

import "fmt"

// Change is a file of the directory of the records that the branch changed or
// deleted, though the base has it.
type Change struct {
	Name    string
	Deleted bool
}

// AcceptedChanges returns those of changes that are records.
func AcceptedChanges(changes []Change) []Change {
	var records []Change
	for _, c := range changes {
		if fileName.MatchString(c.Name) {
			records = append(records, c)
		}
	}
	return records
}

// Warning says what the change of the record, at path, may have done.
func (c Change) Warning(path string) string {
	if c.Deleted {
		return fmt.Sprintf("%s: the branch deleted an accepted decision record, which may drop a decision that still holds", path)
	}
	return fmt.Sprintf("%s: the branch changed an accepted decision record, which may alter a decision without a new one", path)
}
