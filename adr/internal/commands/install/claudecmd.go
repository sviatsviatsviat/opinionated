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
	return `Install the plugin adr@opinionated from the marketplace version this adr requires, or from a newer pin of the project, which can list a newer plugin, for the project in the current directory, or move an installed one to it. The marketplace opinionated is pinned in .claude/settings.json to the version this adr requires; a pin to a newer version or to any other ref, such as a branch, stays, and one to an older version, a release of changelog or none moves. A source in the settings that starts with "-" is refused before claude runs, as claude would read it as an option. Its skill holds the instructions for the agent: when to read the records, how to write one and which commands to run. While it uses the skill, the agent runs adr without asking for permission. The claude command does the work, writes the marketplace and its pin to .claude/settings.json and needs the network. Nothing is printed on success.`
}
