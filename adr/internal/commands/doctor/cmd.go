// Package doctor implements adr doctor.
package doctor

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
)

const installGuide = "https://github.com/sviatsviatsviat/opinionated/blob/main/adr/README.md#install"

// Cmd checks the setup.
type Cmd struct {
	Deps `kong:"-"`
}

// Run prints one line per check.
func (c Cmd) Run() error {
	var report strings.Builder
	failed := false
	for _, check := range []func() (string, string){c.checkRecords, c.checkPath, c.checkPlugin} {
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
	return `Print one line per check, ok or FAIL with a fix, and exit 1 when any fails: the records of --dir pass check, adr is on PATH, and the Claude Code plugin is installed for the current directory, enabled and not older than this binary. No records is fine. A newer plugin passes, and its line says that adr can be updated.`
}

func (c Cmd) checkRecords() (string, string) {
	dir := c.Path("")
	files, err := c.Read()
	if err != nil {
		return "", fmt.Sprintf("%s cannot be read (%v); make it a readable directory", dir, err)
	}
	records := core.ParseRecords(files)
	switch {
	case len(records.Check()) > 0:
		return "", fmt.Sprintf("%s does not pass check; list the problems with the check command", dir)
	case len(files) == 0:
		return fmt.Sprintf("%s has no records", dir), ""
	}
	return fmt.Sprintf("%s passes check", dir), ""
}

func (c Cmd) checkPath() (string, string) {
	path, err := c.LookPath("adr")
	if err != nil {
		return "", fmt.Sprintf("adr is not on PATH; install it as %s says", installGuide)
	}
	return fmt.Sprintf("adr is on PATH (%s)", path), ""
}

func (c Cmd) checkPlugin() (string, string) {
	version, err := c.CheckPlugin()
	if err != nil {
		return "", err.Error()
	}
	return fmt.Sprintf("the Claude Code plugin is installed (%s)", version), ""
}
