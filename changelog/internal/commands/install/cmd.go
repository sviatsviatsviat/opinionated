// Package install implements changelog install, with one subcommand per coding agent.
package install

// Cmd groups the subcommands.
type Cmd struct {
	Claude ClaudeCmd `cmd:"" help:"install or update the plugin for Claude Code"`
}
