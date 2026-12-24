package main

import "io"

type app struct {
	File   string   `help:"path of the changelog" default:"CHANGELOG.md"`
	Show   showCmd  `cmd:"" help:"print the body of a section"`
	Check  checkCmd `cmd:"" help:"check the changelog format"`
	stdout io.Writer
	tags   func(dir string) ([]string, error)
	failed bool
}
