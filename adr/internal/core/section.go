package core

// SectionName names a part of a record for the user: context, options,
// outcome, consequences or arguments, the pros and cons of each option.
type SectionName string

const (
	contextName      SectionName = "context"
	optionsName      SectionName = "options"
	outcomeName      SectionName = "outcome"
	consequencesName SectionName = "consequences"
	argumentsName    SectionName = "arguments"
)

type sectionDef struct {
	name    SectionName
	heading string
	level   int
}

var requiredSections = []sectionDef{
	{contextName, "Context and Problem Statement", 2},
	{optionsName, "Considered Options", 2},
	{outcomeName, "Decision Outcome", 2},
	{argumentsName, "Pros and Cons of the Options", 2},
}

// SectionNames returns the names a user can give, in the order of a record.
func SectionNames() []SectionName {
	return []SectionName{contextName, optionsName, outcomeName, consequencesName, argumentsName}
}
