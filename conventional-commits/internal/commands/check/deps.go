package check

import "io"

// Deps are what Cmd needs from outside.
type Deps struct {
	Stdin  io.Reader
	Stdout io.Writer
	// Fail makes the program exit with 1.
	Fail func()
}
