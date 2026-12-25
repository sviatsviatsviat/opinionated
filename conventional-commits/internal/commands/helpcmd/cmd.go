// Package helpcmd implements conventional-commits help.
package helpcmd

// Cmd prints the help.
type Cmd struct {
	Deps `kong:"-"`

	Command []string `arg:"" optional:"" help:"command to explain; none for the overview"`
}

// Run prints the help of the command.
func (c Cmd) Run() error {
	return c.PrintHelp(c.Command)
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Print what <command> --help prints, or without a command the overview of all of them.`
}
