// Package core holds the rules for the subject of a commit message.
package core

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var types = []string{"feat", "fix", "refactor", "test", "docs", "chore"}

var subjectPattern = regexp.MustCompile(`^(\w+)(?:\(([^)]+)\))?!?: (\S.*)$`)

var generated = []string{
	"fixup! ", "squash! ", "amend! ", `Revert "`, `Reapply "`,
	"Merge branch '", "Merge branches '", "Merge remote-tracking branch '", "Merge remote-tracking branches '",
	"Merge tag '", "Merge tags '", "Merge commit '", "Merge commits '",
}

// Check returns one line for each problem of the subject of the message. An empty
// scopes allows any scope, and a subject that git writes itself has no problem.
func Check(message string, scopes []string) []string {
	subject := subjectOf(message)
	if slices.ContainsFunc(generated, func(prefix string) bool { return strings.HasPrefix(subject, prefix) }) {
		return nil
	}
	m := subjectPattern.FindStringSubmatch(subject)
	if m == nil {
		return []string{fmt.Sprintf(`commit message: subject %q must be "<type>: <subject>" or "<type>(<scope>): <subject>"`, subject)}
	}
	commitType, scope, text := m[1], m[2], m[3]
	var problems []string
	if !slices.Contains(types, commitType) {
		problems = append(problems, "commit message: type "+oneOf(commitType, types))
	}
	if scope != "" && len(scopes) > 0 && !slices.Contains(scopes, scope) {
		problems = append(problems, "commit message: scope "+oneOf(scope, scopes))
	}
	if strings.HasSuffix(text, ".") {
		problems = append(problems, "commit message: subject must not end with a period")
	}
	return problems
}

func subjectOf(message string) string {
	for line := range strings.Lines(message) {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			return strings.TrimRight(line, " \t\r\n")
		}
	}
	return ""
}

func oneOf(got string, allowed []string) string {
	quoted := make([]string, len(allowed))
	for i, a := range allowed {
		quoted[i] = fmt.Sprintf("%q", a)
	}
	list := strings.Join(quoted, ", ")
	if n := len(quoted); n > 1 {
		list = fmt.Sprintf("%s or %s", strings.Join(quoted[:n-1], ", "), quoted[n-1])
	}
	return fmt.Sprintf("must be %s, not %q", list, got)
}
