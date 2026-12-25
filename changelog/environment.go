package main

import (
	"fmt"
	"io"
	"os/exec"
	"time"
)

type environment struct {
	stdin        io.Reader
	stdout       io.Writer
	stderr       io.Writer
	now          func() time.Time
	lookPath     func(command string) (string, error)
	claude       func(command *exec.Cmd) ([]byte, error)
	readSettings func() ([]byte, error)
}

func (e environment) report(line, warning string) error {
	if _, err := fmt.Fprintln(e.stdout, line); err != nil {
		return err
	}
	_, err := io.WriteString(e.stderr, warning)
	return err
}
