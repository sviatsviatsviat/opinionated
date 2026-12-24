package install

// Deps are what the subcommand of an agent needs from outside.
type Deps struct {
	Install   func() error
	SkillPath string
}
