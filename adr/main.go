// Command adr checks the architecture decision records of a project.
package main

import (
	_ "embed"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/alecthomas/kong"

	"github.com/sviatsviatsviat/opinionated/adr/internal/agents/claude"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/check"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/doctor"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/helpcmd"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/install"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/list"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/newcmd"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/search"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/show"
	"github.com/sviatsviatsviat/opinionated/adr/internal/commands/version"
	"github.com/sviatsviatsviat/opinionated/adr/internal/core"
	"github.com/sviatsviatsviat/opinionated/adr/internal/git"
	"github.com/sviatsviatsviat/opinionated/adr/internal/manifest"
	"github.com/sviatsviatsviat/opinionated/adr/internal/recorddir"
	"github.com/sviatsviatsviat/opinionated/adr/internal/template"
)

const description = `adr — write, read and check the architecture decision records of a project.

Typical use:

	adr new "Store sessions in files"  create the next record from the template
	adr list                           list the records
	adr show 2                         print what was decided in ADR-0002
	adr search sessions files          find the sections that answer a question
	adr check                          print each problem of the records
	adr check --dir=docs/adr           the same, for records kept elsewhere
	adr check git origin/main          also warn of the records the branch changed

Exit codes:

	0  success
	1  invalid usage, a command error or findings of check`

//go:embed plugin/.claude-plugin/plugin.json
var pluginManifest []byte

const requiredMarketplace = 2

type app struct {
	Dir     recorddir.Dir `help:"directory of the records" default:"docs/decisions"`
	New     newcmd.Cmd    `cmd:"" help:"create the next record from the template"`
	List    list.Cmd      `cmd:"" help:"list the records"`
	Show    show.Cmd      `cmd:"" help:"print a record"`
	Search  search.Cmd    `cmd:"" help:"find sections of records by words"`
	Check   check.Cmd     `cmd:"" help:"check the records"`
	Install install.Cmd   `cmd:"" help:"install the plugin that teaches a coding agent to use adr"`
	Doctor  doctor.Cmd    `cmd:"" help:"check the records, the binary on PATH and the plugin"`
	Version version.Cmd   `cmd:"" help:"print the version of adr"`
	Help    helpcmd.Cmd   `cmd:"" help:"explain a command"`
}

type environment struct {
	stdout       io.Writer
	stderr       io.Writer
	lookPath     func(command string) (string, error)
	claude       func(command *exec.Cmd) ([]byte, error)
	readSettings func() ([]byte, error)
}

func main() {
	env := environment{stdout: os.Stdout, stderr: os.Stderr, lookPath: exec.LookPath, claude: claude.Run, readSettings: func() ([]byte, error) { return os.ReadFile(filepath.Join(".claude", "settings.json")) }}
	os.Exit(run(os.Args[1:], env))
}

func run(args []string, env environment) int {
	a := &app{}
	helped, failed := false, false
	read := func() ([]core.File, error) {
		entries, err := a.Dir.Read()
		files := make([]core.File, len(entries))
		for i, e := range entries {
			files[i] = core.File{Name: e.Name, Regular: e.Regular, Data: e.Data}
		}
		return files, err
	}
	path := func(name string) string { return a.Dir.Path(name) }
	a.Check.Deps = check.Deps{Read: read, Path: path, Stdout: env.stdout, Stderr: env.stderr,
		Changed: func(base string) ([]core.Change, error) {
			changes, err := git.Changes(string(a.Dir), base)
			result := make([]core.Change, len(changes))
			for i, c := range changes {
				result[i] = core.Change{Name: c.Name, Deleted: c.Deleted}
			}
			return result, err
		}, Fail: func() { failed = true }}
	a.New.Deps = newcmd.Deps{Read: read, Path: path, Create: func(name string, data []byte) error { return a.Dir.Create(name, data) }, Template: template.Text, Stdout: env.stdout}
	a.List.Deps = list.Deps{Read: read, Path: path, Stdout: env.stdout}
	a.Show.Deps = show.Deps{Read: read, Stdout: env.stdout}
	a.Search.Deps = search.Deps{Read: read, Stdout: env.stdout}
	ownVersion := func() (string, error) { return manifest.Version(pluginManifest) }
	plugin := claude.Plugin{Run: env.claude, Version: ownVersion, Marketplace: requiredMarketplace, IsOlder: core.IsOlder, ReadSettings: env.readSettings}
	a.Install.Claude.Deps = install.Deps{Install: plugin.Install}
	a.Doctor.Deps = doctor.Deps{Read: read, Path: path, Stdout: env.stdout, LookPath: env.lookPath, CheckPlugin: plugin.Check, Fail: func() { failed = true }}
	a.Version.Deps = version.Deps{Stdout: env.stdout, Version: ownVersion}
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
