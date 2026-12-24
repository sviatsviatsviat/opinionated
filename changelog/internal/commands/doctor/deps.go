package doctor

import "io"

// Changelog is the file to check.
type Changelog interface {
	Path() string
	Read() ([]byte, error)
}

// Deps are what Cmd needs from outside.
type Deps struct {
	Changelog Changelog
	Stdout    io.Writer
	// LookPath finds a command on PATH.
	LookPath func(command string) (string, error)
	// CheckSkill tells whether the installed skill is current.
	CheckSkill func() (bool, error)
	SkillPath  string
	// Fail makes the program exit with 1.
	Fail func()
}
