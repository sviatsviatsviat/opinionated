// Package doctor implements changelog doctor.
package doctor

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
)

const installGuide = "https://github.com/sviatsviatsviat/opinionated/blob/main/changelog/README.md#install"

// Cmd checks the setup.
type Cmd struct {
	Deps `kong:"-"`
}

// Run prints one line per check.
func (c Cmd) Run() error {
	var report strings.Builder
	failed := false
	for _, check := range []func() (string, string){c.checkChangelog, c.checkPath, c.checkPlugin} {
		ok, fail := check()
		if fail == "" {
			fmt.Fprintf(&report, "ok    %s\n", ok)
		} else {
			failed = true
			fmt.Fprintf(&report, "FAIL  %s\n", fail)
		}
	}
	if failed {
		c.Fail()
	}
	_, err := fmt.Fprint(c.Stdout, report.String())
	return err
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print one line per check, ok or FAIL with a fix, and exit 1 when any fails: the changelog can be read and passes check, changelog is on PATH, and the Claude Code plugin is installed for the current directory, enabled and not older than this binary. A newer plugin passes, and its line says that changelog can be updated.`
}

func (c Cmd) checkChangelog() (string, string) {
	source, err := c.Changelog.Read()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", fmt.Sprintf("%s does not exist; create it with the init command", c.Changelog.Path())
	case err != nil:
		return "", fmt.Sprintf("%s cannot be read (%v); make it a readable file", c.Changelog.Path(), err)
	}
	if len(core.Check(core.Parse(source))) > 0 {
		return "", fmt.Sprintf("%s does not pass check; list the problems with the check command", c.Changelog.Path())
	}
	return fmt.Sprintf("%s passes check", c.Changelog.Path()), ""
}

func (c Cmd) checkPath() (string, string) {
	path, err := c.LookPath("changelog")
	if err != nil {
		return "", fmt.Sprintf("changelog is not on PATH; install it as %s says", installGuide)
	}
	return fmt.Sprintf("changelog is on PATH (%s)", path), ""
}

func (c Cmd) checkPlugin() (string, string) {
	version, err := c.CheckPlugin()
	if err != nil {
		return "", err.Error()
	}
	return fmt.Sprintf("the Claude Code plugin is installed (%s)", version), ""
}
