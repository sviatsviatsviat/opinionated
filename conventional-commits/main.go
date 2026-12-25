// Command conventional-commits checks a commit message against the Conventional Commits format.
package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"

	"github.com/alecthomas/kong"

	"github.com/sviatsviatsviat/opinionated/conventional-commits/internal/commands/check"
	"github.com/sviatsviatsviat/opinionated/conventional-commits/internal/commands/helpcmd"
	"github.com/sviatsviatsviat/opinionated/conventional-commits/internal/commands/version"
	"github.com/sviatsviatsviat/opinionated/conventional-commits/internal/manifest"
)

const requiredMarketplace = 3

const description = `conventional-commits — check a commit message against the Conventional Commits format.

Typical use, as the commit-msg hook of a project (git passes the path of the message in $1):

	#!/bin/sh
	exec conventional-commits check --scopes=ci,deps,agents <"$1"

	git log -1 --format=%%B | conventional-commits check   check a commit already made

To give a coding agent the skill that says how to write a message, add the plugin to the project:

	claude plugin marketplace add sviatsviatsviat/opinionated@marketplace/v%[1]d --scope=project
	claude plugin install conventional-commits@opinionated --scope=project

Skip the first command when the project already uses marketplace/v%[1]d or a newer one: it replaces the pin of the marketplace in .claude/settings.json, an older pin as well as a newer one.

Exit codes:

	0  success
	1  invalid usage, a command error or a problem in the message`

//go:embed plugin/.claude-plugin/plugin.json
var pluginManifest []byte

type app struct {
	Check   check.Cmd   `cmd:"" help:"check the commit message on stdin"`
	Version version.Cmd `cmd:"" help:"print the version of conventional-commits"`
	Help    helpcmd.Cmd `cmd:"" help:"explain a command"`
}

type environment struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

func main() {
	os.Exit(run(os.Args[1:], environment{stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr}))
}

func run(args []string, env environment) int {
	a := &app{}
	helped, failed := false, false
	a.Check.Deps = check.Deps{Stdin: env.stdin, Stdout: env.stdout, Fail: func() { failed = true }}
	a.Version.Deps = version.Deps{Stdout: env.stdout, Version: func() (string, error) { return manifest.Version(pluginManifest) }}
	parser := kong.Must(a,
		kong.Name("conventional-commits"),
		kong.Description(fmt.Sprintf(description, requiredMarketplace)),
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
