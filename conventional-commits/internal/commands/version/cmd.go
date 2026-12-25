// Package version implements conventional-commits version.
package version

import "fmt"

// Cmd prints the version.
type Cmd struct {
	Deps `kong:"-"`
}

// Run prints the version.
func (c Cmd) Run() error {
	version, err := c.Version()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(c.Stdout, "v%s\n", version)
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print the version of conventional-commits as vX.Y.Z. A binary built between releases prints the last one.`
}
