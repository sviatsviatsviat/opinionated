// Command adr checks the architecture decision records of a project.
package main

import (
	_ "embed"
	"io"
	"os"

	"github.com/alecthomas/kong"

	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/check"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/helpcmd"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/version"
	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
	"github.com/sviatsviatsviat/opinionated/adr/internal/git"
	"github.com/sviatsviatsviat/opinionated/adr/internal/manifest"
	"github.com/sviatsviatsviat/opinionated/adr/internal/recorddir"
)

const description = `adr — check the architecture decision records of a project.

Typical use:

	adr check                 print each problem of the records
	adr check --dir=docs/adr  the same, for records kept elsewhere
	adr check git origin/main also warn of the records the branch changed

Exit codes:

	0  success
	1  invalid usage, a command error or findings of check`

//go:embed plugin/.claude-plugin/plugin.json
var pluginManifest []byte

type app struct {
	Dir     recorddir.Dir `help:"directory of the records" default:"docs/decisions"`
	Check   check.Cmd     `cmd:"" help:"check the records"`
	Version version.Cmd   `cmd:"" help:"print the version of adr"`
	Help    helpcmd.Cmd   `cmd:"" help:"explain a command"`
}

type environment struct {
	stdout io.Writer
	stderr io.Writer
}

func main() {
	os.Exit(run(os.Args[1:], environment{stdout: os.Stdout, stderr: os.Stderr}))
}

func run(args []string, env environment) int {
	a := &app{}
	helped, failed := false, false
	checkDeps := check.Deps{Read: func() ([]core.File, error) {
		entries, err := a.Dir.Read()
		files := make([]core.File, len(entries))
		for i, e := range entries {
			files[i] = core.File{Name: e.Name, Regular: e.Regular, Data: e.Data}
		}
		return files, err
	}, Path: func(name string) string { return a.Dir.Path(name) }, Stdout: env.stdout, Stderr: env.stderr,
		Changed: func(base string) ([]core.Change, error) {
			changes, err := git.Changes(string(a.Dir), base)
			result := make([]core.Change, len(changes))
			for i, c := range changes {
				result[i] = core.Change{Name: c.Name, Deleted: c.Deleted}
			}
			return result, err
		}, Fail: func() { failed = true }}
	a.Check.Deps = checkDeps
	a.Version.Deps = version.Deps{Stdout: env.stdout, Version: func() (string, error) { return manifest.Version(pluginManifest) }}
	parser := kong.Must(a,
		kong.Name("adr"),
		kong.Description(description),
		kong.Writers(env.stdout, env.stderr),
		// Kong keeps parsing after --help, so remember it instead of exiting.
		kong.Exit(func(int) { helped = true }),
	)
	a.Help.Deps = helpcmd.Deps{PrintHelp: func(command []string) error {
		if _, err := parser.Parse(append(command, "--help")); !helped {
			return err
		}
		return nil
	}}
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
