package helpcmd

// Deps are what Cmd needs from outside.
type Deps struct {
	PrintHelp func(command []string) error
}
