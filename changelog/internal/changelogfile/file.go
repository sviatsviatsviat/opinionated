// Package changelogfile reads and writes the changelog on disk.
package changelogfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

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

// Change replaces the content with what edit makes of it, and leaves it as it is when edit fails.
func (f File) Change(edit func(source []byte) ([]byte, error)) error {
	source, err := f.Read()
	if err != nil {
		return err
	}
	changed, err := edit(source)
	if err != nil {
		return err
	}
	return os.WriteFile(string(f), changed, 0o600)
}

// Create writes a new file; an existing one, whatever it holds, is an error and stays as it is.
func (f File) Create(content []byte) error {
	_, err := os.Lstat(string(f))
	if err == nil {
		return fmt.Errorf("%s already exists", f)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	file, err := os.Create(string(f))
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
}
