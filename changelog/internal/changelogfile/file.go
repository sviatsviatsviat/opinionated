// Package changelogfile reads the changelog from disk.
package changelogfile

import "os"

// File is the path of the changelog.
type File string

// Path returns the path as given.
func (f File) Path() string {
	return string(f)
}

// Read returns the content.
func (f File) Read() ([]byte, error) {
	return os.ReadFile(string(f))
}
