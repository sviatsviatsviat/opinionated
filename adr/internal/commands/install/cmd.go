// Package install implements adr install, with one subcommand per coding agent.
package install

// Cmd groups the subcommands.
type Cmd struct {
	Claude ClaudeCmd `cmd:"" help:"install or update the plugin for Claude Code"`
}
