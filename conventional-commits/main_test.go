package main

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"
)

const (
	checkCmd   = "check"
	scopesFlag = "--scopes="
	formText   = `commit message: subject "Add a rule" must be "<type>: <subject>" or "<type>(<scope>): <subject>"`
	typeText   = `commit message: type must be "feat", "fix", "refactor", "test", "docs" or "chore", not "feature"`
	scopeText  = `commit message: scope must be "hook" or "ci", not "web"`
	periodText = "commit message: subject must not end with a period"
	scopesErr  = "conventional-commits: error: --scopes needs at least one name and no empty names\n"
)

func runWith(message string, args ...string) (stdout, stderr string, code int) {
	var out, errOut bytes.Buffer
	code = run(args, environment{stdin: strings.NewReader(message), stdout: &out, stderr: &errOut})
	return out.String(), errOut.String(), code
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name, message string
		args          []string
		wantOut       string
		wantStatus    int
	}{
		{name: "a known scope after comments and blank lines", message: "# comment\n\nfeat(hook): add a rule\n\nBody.\n", args: []string{checkCmd, scopesFlag + "hook,ci"}},
		{name: "no scope and a breaking marker", message: "refactor!: drop the option", args: []string{checkCmd, scopesFlag + "hook,ci"}},
		{name: "a breaking marker after a scope", message: "feat(hook)!: add a rule", args: []string{checkCmd, scopesFlag + "hook"}},
		{name: "any scope without the flag", message: "fix(anything)!: keep it\n", args: []string{checkCmd}},
		{name: "Windows line endings", message: "docs: say why\r\n\r\nBody\r\n", args: []string{checkCmd}},
		{name: "a repeated flag", message: "feat(ci): add a rule", args: []string{checkCmd, scopesFlag + "hook", scopesFlag + "ci"}},
		{name: "git wrote the subject", message: "fixup! add a rule\n", args: []string{checkCmd}},
		{name: "not a conventional commit", message: "Add a rule\n", args: []string{checkCmd}, wantOut: formText + "\n", wantStatus: 1},
		{name: "an empty message", message: "", args: []string{checkCmd}, wantOut: `commit message: subject "" must be "<type>: <subject>" or "<type>(<scope>): <subject>"` + "\n", wantStatus: 1},
		{name: "nothing but comments", message: "\n# feat: a comment\n", args: []string{checkCmd}, wantOut: `commit message: subject "" must be "<type>: <subject>" or "<type>(<scope>): <subject>"` + "\n", wantStatus: 1},
		{name: "a form problem comes alone", message: "feat(web) add a page.\n", args: []string{checkCmd, scopesFlag + "hook"}, wantOut: `commit message: subject "feat(web) add a page." must be "<type>: <subject>" or "<type>(<scope>): <subject>"` + "\n", wantStatus: 1},
		{name: "every problem of one subject", message: "feature(web): add a page. \n", args: []string{checkCmd, scopesFlag + "hook,ci"}, wantOut: typeText + "\n" + scopeText + "\n" + periodText + "\n", wantStatus: 1},
		{name: "a period only", message: "feat: add a page.\n", args: []string{checkCmd}, wantOut: periodText + "\n", wantStatus: 1},
		{name: "a scope outside the list", message: "feat(web): add a page", args: []string{checkCmd, scopesFlag + "hook,ci"}, wantOut: scopeText + "\n", wantStatus: 1},
		{name: "a hand-written merge", message: "Merge branch handling into core\n", args: []string{checkCmd}, wantOut: `commit message: subject "Merge branch handling into core" must be "<type>: <subject>" or "<type>(<scope>): <subject>"` + "\n", wantStatus: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runWith(tt.message, tt.args...)
			if stdout != tt.wantOut || stderr != "" || code != tt.wantStatus {
				t.Errorf("stdout = %q, stderr = %q, exit %d; want %q, no stderr, exit %d", stdout, stderr, code, tt.wantOut, tt.wantStatus)
			}
		})
	}
}

func TestCheck_scopesUsageErrors(t *testing.T) {
	for _, flags := range [][]string{{scopesFlag}, {"--scopes=a,,b"}, {"--scopes=,a"}, {"--scopes=a,"}, {"--scopes=a", scopesFlag}} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			stdout, stderr, code := runWith("feat(a): add a rule", append([]string{checkCmd}, flags...)...)
			if stdout != "" || stderr != scopesErr || code != 1 {
				t.Errorf("stdout = %q, stderr = %q, exit %d; want the usage error and exit 1", stdout, stderr, code)
			}
		})
	}
}

func TestVersionAndHelp(t *testing.T) {
	stdout, _, code := runWith("", "version")
	if code != 0 || !strings.HasPrefix(stdout, "v") {
		t.Fatalf("version printed %q, exit %d", stdout, code)
	}
	stdout, _, code = runWith("", "help", checkCmd)
	if code != 0 || !strings.Contains(stdout, "Usage: conventional-commits check") || !strings.Contains(stdout, "--scopes") {
		t.Fatalf("help check printed %q, exit %d", stdout, code)
	}
	stdout, _, code = runWith("", "help")
	if code != 0 || !strings.Contains(stdout, "Usage: conventional-commits <command>") || !strings.Contains(stdout, `exec conventional-commits check --scopes=ci,deps,agents <"$1"`) {
		t.Fatalf("help printed %q, exit %d", stdout, code)
	}
}

func TestUsageError(t *testing.T) {
	_, stderr, code := runWith("", "frobnicate")
	if code != 1 || !strings.HasPrefix(stderr, "conventional-commits: error: ") {
		t.Fatalf("stderr = %q, exit %d, want a conventional-commits: error: and exit 1", stderr, code)
	}
}

// The skill lists the types for the agent that writes the message, so it must
// list the ones check accepts, which check names when it refuses a type.
func TestSkill_listsTheAcceptedTypes(t *testing.T) {
	stdout, _, _ := runWith("feature: add a rule", checkCmd)
	accepted := regexp.MustCompile(`"(\w+)"`).FindAllStringSubmatch(strings.SplitN(stdout, " not ", 2)[0], -1)
	skill, err := os.ReadFile("plugin/skills/conventional-commits/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile("(?m)^- Types: .*$").FindString(string(skill))
	listed := regexp.MustCompile("`(\\w+)`").FindAllStringSubmatch(line, -1)
	if len(accepted) == 0 || len(listed) != len(accepted) {
		t.Fatalf("the skill lists %d types in %q, check accepts %d in %q", len(listed), line, len(accepted), stdout)
	}
	for i, m := range accepted {
		if listed[i][1] != m[1] {
			t.Errorf("type %d is %q in the skill, %q in check", i, listed[i][1], m[1])
		}
	}
}
