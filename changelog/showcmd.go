package main

import (
	"fmt"
	"os"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/keepachangelog"
)

type showCmd struct {
	Version string `arg:"" optional:"" default:"Unreleased" help:"section to print"`
	Raw     bool   `help:"keep the list markers as written"`
}

func (c showCmd) Run(a *app) error {
	source, err := os.ReadFile(a.File)
	if err != nil {
		return err
	}
	section, ok := keepachangelog.Parse(source).Find(c.Version)
	if !ok {
		return fmt.Errorf("%s has no section %q", a.File, c.Version)
	}
	body := section.Numbered(source)
	if c.Raw {
		body = section.Raw(source)
	}
	_, err = fmt.Fprint(a.stdout, body)
	return err
}

func (showCmd) Help() string {
	return `Print the body of a section without its heading and trailing link definitions.

Each entry's list marker is replaced with its number, 1., 2., restarting in every kind, so that an entry can be named by number. --raw prints the body as written, for release notes. An empty section prints nothing; an absent one is an error.`
}
