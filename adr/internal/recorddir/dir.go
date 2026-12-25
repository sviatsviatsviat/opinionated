// Package recorddir reads the directory of the decision records.
package recorddir

import (
	"errors"
	"fmt"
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
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if len(entries) == 0 {
		// Windows may report a file in place of the directory as missing or empty.
		info, statErr := os.Stat(string(d))
		switch {
		case statErr == nil && !info.IsDir():
			return nil, fmt.Errorf("%s is not a directory", d)
		case statErr != nil && !errors.Is(statErr, fs.ErrNotExist):
			return nil, statErr
		}
		return nil, nil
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

// Create writes a new file called name, and the directory when it does not
// exist. It fails when the file exists.
func (d Dir) Create(name string, data []byte) error {
	if err := os.MkdirAll(string(d), 0o750); err != nil {
		return err
	}
	file, err := os.OpenFile(d.Path(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return errors.Join(err, file.Close())
	}
	return file.Close()
}
