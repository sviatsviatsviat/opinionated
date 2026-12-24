package version

import "io"

// Deps are what Cmd needs from outside.
type Deps struct {
	Stdout io.Writer
	// Version returns the version of this binary, without a v.
	Version func() (string, error)
}
