package install

// ClaudeCmd installs the plugin of Claude Code.
type ClaudeCmd struct {
	Deps `kong:"-"`
}

// Run installs the plugin.
func (c ClaudeCmd) Run() error {
	return c.Install()
}

// Help returns the long help.
func (ClaudeCmd) Help() string {
	return `Install the plugin changelog@opinionated of the same version as this changelog for the project in the current directory, or move an installed one to it. Its skill holds the instructions for the agent: what gets an entry, how to write it and which commands to run. While it uses the skill, the agent runs changelog without asking for permission. The claude command does the work, writes the plugin and its release to .claude/settings.json and needs the network. Nothing is printed on success.`
}
