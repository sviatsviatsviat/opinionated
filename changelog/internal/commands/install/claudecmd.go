package install

import "fmt"

// ClaudeCmd installs the skill of Claude Code.
type ClaudeCmd struct {
	Deps `kong:"-"`
}

// Run installs the skill.
func (c ClaudeCmd) Run() error {
	return c.Install()
}

// Help returns the long help.
func (c ClaudeCmd) Help() string {
	return fmt.Sprintf(`Write %s in the current directory, the skill with the instructions for the agent: what gets an entry, how to write it and which commands to run. While it uses the skill, the agent runs changelog without asking for permission. An existing file is replaced. Nothing is printed on success.`, c.SkillPath)
}
