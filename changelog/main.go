// Command changelog reads, searches, checks and edits Keep a Changelog files.
package main

import (
	"io"
	"os"
	"time"

	"github.com/alecthomas/kong"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/changelogfile"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/add"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/check"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/edit"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/initcmd"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/release"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/remove"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/search"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/show"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/yank"
)

const description = `changelog — read, search, check and edit a Keep a Changelog file by meaning.

Exit codes:

	0  success
	1  invalid usage, a command error or findings of check

Invalid usage or an impossible edit leaves the file as it was.`

type app struct {
	File    changelogfile.File `help:"path of the changelog" default:"CHANGELOG.md"`
	Init    initcmd.Cmd        `cmd:"" help:"create the changelog with an empty Unreleased section"`
	Show    show.Cmd           `cmd:"" help:"print the body of a section"`
	Search  search.Cmd         `cmd:"" help:"find entries by words"`
	Check   check.Cmd          `cmd:"" help:"check the changelog format"`
	Add     add.Cmd            `cmd:"" help:"add an entry under Unreleased"`
	Edit    edit.Cmd           `cmd:"" help:"replace the text of an Unreleased entry"`
	Remove  remove.Cmd         `cmd:"" help:"remove an Unreleased entry"`
	Release release.Cmd        `cmd:"" help:"turn Unreleased into a release"`
	Yank    yank.Cmd           `cmd:"" help:"mark a release as withdrawn"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, time.Now))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, now func() time.Time) int {
	a := &app{}
	helped, failed := false, false
	changeEntry := func(arg string, edit func(source []byte, entry string) ([]byte, error)) error {
		entry := arg
		if arg == "-" {
			text, err := io.ReadAll(stdin)
			if err != nil {
				return err
			}
			entry = string(text)
		}
		return a.File.Change(func(source []byte) ([]byte, error) { return edit(source, entry) })
	}
	a.Init.Deps = initcmd.Deps{Changelog: &a.File}
	a.Show.Deps = show.Deps{Changelog: &a.File, Stdout: stdout}
	a.Search.Deps = search.Deps{Changelog: &a.File, Stdout: stdout}
	a.Check.Deps = check.Deps{Changelog: &a.File, Stdout: stdout, Fail: func() { failed = true }}
	a.Add.Deps = add.Deps{ChangeEntry: changeEntry}
	a.Edit.Deps = edit.Deps{ChangeEntry: changeEntry}
	a.Remove.Deps = remove.Deps{Changelog: &a.File}
	a.Release.Deps = release.Deps{Changelog: &a.File, Now: now}
	a.Yank.Deps = yank.Deps{Changelog: &a.File}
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
