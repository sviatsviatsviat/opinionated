// Command changelog reads, searches, checks and edits Keep a Changelog files.
package main

import (
	"cmp"
	_ "embed"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/alecthomas/kong"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/agents/claude"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/changelogfile"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/add"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/check"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/doctor"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/edit"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/helpcmd"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/initcmd"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/install"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/release"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/remove"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/search"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/show"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/version"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/commands/yank"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/core"
	"github.com/sviatsviatsviat/opinionated/changelog/internal/npm"
)

const description = `changelog — read, search, check and edit a Keep a Changelog file by meaning, and teach coding agents to use it (install, doctor).

Typical use:

	changelog init                        create the changelog, once
	changelog add fixed "No more crash."  record a change users notice
	changelog show                        see what the next release has
	changelog release v1.2.0              turn it into a release

Exit codes:

	0  success
	1  invalid usage, a command error or findings of check or doctor

Invalid usage or an impossible edit leaves the file as it was.`

//go:embed plugin/.claude-plugin/plugin.json
var pluginManifest []byte

const requiredMarketplace = 1

type app struct {
	File    changelogfile.File `help:"path of the changelog" default:"CHANGELOG.md"`
	Init    initcmd.Cmd        `cmd:"" help:"create the changelog with an empty Unreleased section"`
	Show    show.Cmd           `cmd:"" help:"print the body of a section"`
	Search  search.Cmd         `cmd:"" help:"find entries by words"`
	Check   check.Cmd          `cmd:"" help:"check the changelog format"`
	Add     add.Cmd            `cmd:"" help:"add an entry under Unreleased"`
	Edit    edit.Cmd           `cmd:"" help:"replace an Unreleased entry, or a part of it"`
	Remove  remove.Cmd         `cmd:"" help:"remove an Unreleased entry"`
	Release release.Cmd        `cmd:"" help:"turn Unreleased into a release"`
	Yank    yank.Cmd           `cmd:"" help:"mark a release as withdrawn"`
	Install install.Cmd        `cmd:"" help:"install the plugin that teaches a coding agent to use changelog"`
	Doctor  doctor.Cmd         `cmd:"" help:"check the changelog, the binary on PATH and the plugin"`
	Version version.Cmd        `cmd:"" help:"print the version of changelog"`
	Help    helpcmd.Cmd        `cmd:"" help:"explain a command"`
}

func main() {
	env := environment{stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr, now: time.Now, lookPath: exec.LookPath, claude: claude.Run, readSettings: func() ([]byte, error) { return os.ReadFile(filepath.Join(".claude", "settings.json")) }}
	os.Exit(run(os.Args[1:], env))
}

func run(args []string, env environment) int {
	a := &app{}
	helped, failed := false, false
	text := func(arg string) (string, error) {
		if arg != "-" {
			return arg, nil
		}
		stdin, err := io.ReadAll(env.stdin)
		return string(stdin), err
	}
	changeEntry := func(arg string, edit func(source []byte, entry string) ([]byte, error)) error {
		entry, err := text(arg)
		if err != nil {
			return err
		}
		return a.File.Change(func(source []byte) ([]byte, error) { return edit(source, entry) })
	}
	a.Init.Deps = initcmd.Deps{Changelog: &a.File}
	a.Show.Deps = show.Deps{Changelog: &a.File, Stdout: env.stdout}
	a.Search.Deps = search.Deps{Changelog: &a.File, Stdout: env.stdout}
	a.Check.Deps = check.Deps{Changelog: &a.File, Stdout: env.stdout, NpmVersion: func() (string, string, error) { return npm.Version(filepath.Dir(a.File.Path())) }, Fail: func() { failed = true }}
	a.Add.Deps = add.Deps{ChangeEntry: changeEntry, Report: env.report}
	a.Edit.Deps = edit.Deps{Changelog: &a.File, Text: text, Report: env.report}
	a.Remove.Deps = remove.Deps{Changelog: &a.File, Stdout: env.stdout}
	a.Release.Deps = release.Deps{Changelog: &a.File, Now: env.now}
	a.Yank.Deps = yank.Deps{Changelog: &a.File}
	plugin := claude.Plugin{Run: env.claude, Manifest: pluginManifest, Marketplace: requiredMarketplace, IsOlder: core.IsOlder, ReadSettings: env.readSettings}
	a.Install.Claude.Deps = install.Deps{Install: plugin.Install}
	a.Doctor.Deps = doctor.Deps{Changelog: &a.File, Stdout: env.stdout, LookPath: env.lookPath, CheckPlugin: plugin.Check, Fail: func() { failed = true }}
	a.Version.Deps = version.Deps{Stdout: env.stdout, Version: plugin.Version}
	parser := kong.Must(a,
		kong.Name("changelog"),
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
	if err != nil {
		err = cmp.Or(core.LegacyArgs(args), err)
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
