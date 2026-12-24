package initcmd

// Changelog is the file to create.
type Changelog interface {
	Create(content []byte) error
}

// Deps are what Cmd needs from outside.
type Deps struct {
	Changelog Changelog
}
