// Command changelog shows and checks Keep a Changelog files.
package main

import (
	"io"
	"os"

	"github.com/alecthomas/kong"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/changelogfile"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/check"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/show"
)

const description = `changelog — show and check a Keep a Changelog file.

Exit codes:

	0  success
	1  invalid usage, a command error or findings of check`

type app struct {
	File  changelogfile.File `help:"path of the changelog" default:"CHANGELOG.md"`
	Show  show.Cmd           `cmd:"" help:"print the body of a section"`
	Check check.Cmd          `cmd:"" help:"check the changelog format"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	a := &app{}
	helped, failed := false, false
	a.Show.Deps = show.Deps{Changelog: &a.File, Stdout: stdout}
	a.Check.Deps = check.Deps{Changelog: &a.File, Stdout: stdout, Fail: func() { failed = true }}
	parser := kong.Must(a,
		kong.Name("changelog"),
		kong.Description(description),
		kong.Writers(stdout, stderr),
		// Kong keeps parsing after --help, so remember it instead of exiting.
		kong.Exit(func(int) { helped = true }),
	)
	parsed, err := parser.Parse(args)
	if helped {
		return 0
	}
	if err == nil {
		err = parsed.Run()
	}
	if err != nil {
		// Not FatalIfErrorf: Kong exits with 80 on a parse error.
		parser.Errorf("%v", err)
		return 1
	}
	if failed {
		return 1
	}
	return 0
}
