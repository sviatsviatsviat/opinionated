// Package check implements conventional-commits check.
package check

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/opinionated/conventional-commits/internal/core"
)

// Cmd checks the subject of the commit message on stdin.
type Cmd struct {
	Deps `kong:"-"`

	Scopes []string `help:"the scopes a commit may name, separated by commas or by repeating the flag; any scope when not given" sep:"none"`
}

// Run prints each problem of the subject and fails when there is one.
func (c Cmd) Run() error {
	scopes, err := splitScopes(c.Scopes)
	if err != nil {
		return err
	}
	message, err := io.ReadAll(c.Stdin)
	if err != nil {
		return err
	}
	problems := core.Check(string(message), scopes)
	if len(problems) == 0 {
		return nil
	}
	c.Fail()
	_, err = fmt.Fprintln(c.Stdout, strings.Join(problems, "\n"))
	return err
}

func splitScopes(values []string) ([]string, error) {
	// Kong's own separator drops a trailing comma and an empty list, which would
	// silently allow every scope.
	var scopes []string
	for _, value := range values {
		scopes = append(scopes, strings.Split(value, ",")...)
	}
	if values != nil && slices.Contains(scopes, "") {
		return nil, errors.New("--scopes needs at least one name and no empty names")
	}
	return scopes, nil
}

// Help returns the long help.
func (Cmd) Help() string {
	return `Read one commit message from stdin and print each problem of its subject, one per line, then exit 1. Print nothing and exit 0 when there is none.

The subject is the first line that is neither blank nor starts with #. It must be "<type>: <subject>" or "<type>(<scope>): <subject>", with ! before the colon for a breaking change. The type is feat, fix, refactor, test, docs or chore. With --scopes, a scope must be one of the names; a subject without a scope always passes. The subject must not end with a period. A form problem is printed alone, since the other parts are unknown.

A subject that git writes itself passes: one that starts with fixup! , squash! , amend! , Revert " or Reapply ", or a merge that names a quoted ref, such as Merge branch 'topic'.

--scopes takes names separated by commas and may be repeated. An empty list or an empty name is a usage error, since it would silently allow every scope.`
}
