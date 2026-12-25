// Package recorddir reads the directory of the decision records.
package recorddir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Dir is the path of the directory of the records.
type Dir string

// File is an entry of the directory; Data is empty unless it is a regular file.
type File struct {
	Name    string
	Regular bool
	Data    []byte
}

// Path returns the path of the entry called name, the directory itself for "".
func (d Dir) Path(name string) string {
	return filepath.Join(string(d), name)
}

// Read returns the entries by name. A directory that does not exist has none.
func (d Dir) Read() ([]File, error) {
	entries, err := os.ReadDir(string(d))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	files := make([]File, 0, len(entries))
	for _, entry := range entries {
		file := File{Name: entry.Name(), Regular: entry.Type().IsRegular()}
		if file.Regular {
			if file.Data, err = os.ReadFile(d.Path(entry.Name())); err != nil {
				return nil, err
			}
		}
		files = append(files, file)
	}
	return files, nil
}
