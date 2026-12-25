package core

// SectionName names a part of a record for the user: context, options,
// outcome or arguments, the pros and cons of each option.
type SectionName string

const (
	contextName   SectionName = "context"
	optionsName   SectionName = "options"
	outcomeName   SectionName = "outcome"
	argumentsName SectionName = "arguments"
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
