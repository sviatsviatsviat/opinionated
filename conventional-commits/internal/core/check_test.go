package core

import (
	"slices"
	"testing"
)

func TestCheck(t *testing.T) {
	known := []string{"hook", "ci"}
	tests := []struct {
		name, message string
		scopes        []string
		want          []string
	}{
		{name: "a known scope after comments and blank lines", message: "# comment\n\nfeat(hook): add a rule\n\nBody.\n", scopes: known},
		{name: "no scope and a breaking marker", message: "refactor!: drop the option", scopes: known},
		{name: "a breaking marker after a scope", message: "feat(hook)!: drop the option", scopes: known},
		{name: "any scope when none are configured", message: "fix(anything)!: keep it\n"},
		{name: "Windows line endings", message: "docs: say why\r\n\r\nBody\r\n"},
		{name: "a subject without a scope passes the scope rule", message: "chore: tidy\n", scopes: known},
		{name: "not a conventional commit", message: "Add a rule\n", want: []string{`commit message: subject "Add a rule" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`}},
		{name: "nothing but comments", message: "\n# feat: a comment\n", want: []string{`commit message: subject "" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`}},
		{name: "an empty message", message: "", want: []string{`commit message: subject "" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`}},
		{name: "a form problem comes alone", message: "feat(web) add a page.", scopes: known, want: []string{`commit message: subject "feat(web) add a page." must be "<type>: <subject>" or "<type>(<scope>): <subject>"`}},
		{name: "a missing space after the colon", message: "feat:add a rule", want: []string{`commit message: subject "feat:add a rule" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`}},
		{name: "every problem of one subject", message: "feature(web): add a page. \n", scopes: known, want: []string{`commit message: type must be "feat", "fix", "refactor", "test", "docs" or "chore", not "feature"`, `commit message: scope must be "hook" or "ci", not "web"`, "commit message: subject must not end with a period"}},
		{name: "a scope list of one", message: "feat(web): add a page", scopes: []string{"hook"}, want: []string{`commit message: scope must be "hook", not "web"`}},
		{name: "fixup", message: "fixup! feat: add a rule\n"},
		{name: "squash", message: "squash! add a rule\n"},
		{name: "amend", message: "amend! add a rule\n"},
		{name: "revert", message: "Revert \"feat: add a rule\"\n"},
		{name: "reapply", message: "Reapply \"feat: add a rule\"\n"},
		{name: "merge of a branch", message: "Merge branch 'topic' into main\n"},
		{name: "merge of several branches", message: "Merge branches 'a' and 'b'\n"},
		{name: "merge of a remote-tracking branch", message: "Merge remote-tracking branch 'origin/main'\n"},
		{name: "merge of several remote-tracking branches", message: "Merge remote-tracking branches 'origin/a' and 'origin/b'\n"},
		{name: "merge of a tag", message: "Merge tag 'v1.0.0'\n"},
		{name: "merge of several tags", message: "Merge tags 'a' and 'b'\n"},
		{name: "merge of a commit", message: "Merge commit 'abc123'\n"},
		{name: "merge of several commits", message: "Merge commits 'abc' and 'def'\n"},
		{name: "a merge written by hand", message: "Merge the two parsers\n", want: []string{`commit message: subject "Merge the two parsers" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`}},
		{name: "a merge that names no quoted ref", message: "Merge branch handling into core\n", want: []string{`commit message: subject "Merge branch handling into core" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Check(tt.message, tt.scopes); !slices.Equal(got, tt.want) {
				t.Errorf("Check(%q, %q) = %q, want %q", tt.message, tt.scopes, got, tt.want)
			}
		})
	}
}
