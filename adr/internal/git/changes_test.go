package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	decisions = "docs/decisions"
	first     = "0001-first.md"
	second    = "0002-second.md"
)

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = dir
	command.Env = append(os.Environ(), "LC_ALL=C", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_AUTHOR_NAME=n", "GIT_AUTHOR_EMAIL=n@example.com", "GIT_COMMITTER_NAME=n", "GIT_COMMITTER_EMAIL=n@example.com")
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func write(t *testing.T, root, name, text string) {
	t.Helper()
	path := filepath.Join(root, name)
	must(t, os.MkdirAll(filepath.Dir(path), 0o750))
	must(t, os.WriteFile(path, []byte(text), 0o600))
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, root, message string) {
	t.Helper()
	run(t, root, "add", "-A")
	run(t, root, "commit", "-q", "-m", message)
}

func repository(t *testing.T) string {
	t.Helper()
	// main holds two records and a note, and feature is checked out at the same commit.
	t.Setenv("LC_ALL", "C")
	root := t.TempDir()
	run(t, root, "init", "-q", "-b", "main")
	write(t, root, decisions+"/"+first, "one\n")
	write(t, root, decisions+"/0002-second.md", "two\n")
	write(t, root, decisions+"/notes.txt", "notes\n")
	write(t, root, "adr/0001-first.md", "x\n")
	write(t, root, decisions+"/sub/0003-nested.md", "nested\n")
	write(t, root, "src/app.go", "package app\n")
	commit(t, root, "initial")
	run(t, root, "checkout", "-q", "-b", "feature")
	return root
}

type changeCase struct {
	name  string
	edit  func(t *testing.T, root string)
	want  []Change
	inDir string
	dir   string
}

var changeCases = []changeCase{
	{name: "nothing changed"},
	{name: "committed change and deletion", edit: func(t *testing.T, root string) {
		write(t, root, decisions+"/"+first, "changed\n")
		run(t, root, "rm", "-q", decisions+"/0002-second.md")
		commit(t, root, "edit")
	}, want: []Change{{Name: first}, {Name: second, Deleted: true}}},
	{name: "uncommitted changes", edit: func(t *testing.T, root string) {
		write(t, root, decisions+"/"+first, "changed\n")
		if err := os.Remove(filepath.Join(root, decisions, second)); err != nil {
			t.Fatal(err)
		}
	}, want: []Change{{Name: first}, {Name: second, Deleted: true}}},
	{name: "staged change", edit: func(t *testing.T, root string) {
		write(t, root, decisions+"/"+first, "changed\n")
		run(t, root, "add", "-A")
	}, want: []Change{{Name: first}}},
	{name: "the whole directory deleted", edit: func(t *testing.T, root string) {
		if err := os.RemoveAll(filepath.Join(root, "docs")); err != nil {
			t.Fatal(err)
		}
	}, want: []Change{{Name: first, Deleted: true}, {Name: second, Deleted: true}, {Name: "notes.txt", Deleted: true}}},
	{name: "a record the branch adds", edit: func(t *testing.T, root string) {
		write(t, root, decisions+"/0003-third.md", "three\n")
		commit(t, root, "add")
		write(t, root, decisions+"/0004-fourth.md", "four\n")
		run(t, root, "add", "-A")
	}},
	{name: "what others merged into the base", edit: func(t *testing.T, root string) {
		run(t, root, "checkout", "-q", "main")
		write(t, root, decisions+"/"+first, "changed on main\n")
		run(t, root, "rm", "-q", decisions+"/0002-second.md")
		commit(t, root, "others")
		run(t, root, "checkout", "-q", "feature")
		write(t, root, "src/app.go", "package changed\n")
		commit(t, root, "feature")
	}},
	{name: "a renamed record", edit: func(t *testing.T, root string) {
		run(t, root, "mv", decisions+"/"+first, decisions+"/0001-renamed.md")
		commit(t, root, "rename")
	}, want: []Change{{Name: first, Deleted: true}}},
	{name: "files that are not records", edit: func(t *testing.T, root string) {
		write(t, root, decisions+"/notes.txt", "changed\n")
		write(t, root, decisions+"/sub/0003-nested.md", "changed\n")
		commit(t, root, "notes")
	}, want: []Change{{Name: "notes.txt"}}},
	{name: "a custom directory", edit: func(t *testing.T, root string) {
		write(t, root, "adr/0001-first.md", "y\n")
		write(t, root, decisions+"/"+first, "changed\n")
		commit(t, root, "other")
	}, dir: "adr", want: []Change{{Name: first}}},
	{name: "a subdirectory of the repository", edit: func(t *testing.T, root string) {
		write(t, root, decisions+"/"+first, "changed\n")
		commit(t, root, "edit")
	}, inDir: "src", dir: "../" + decisions, want: []Change{{Name: first}}},
	{name: "an absolute directory", edit: func(t *testing.T, root string) {
		write(t, root, decisions+"/"+first, "changed\n")
		commit(t, root, "edit")
	}, inDir: "src", dir: "ABS", want: []Change{{Name: first}}},
}

func TestChanges(t *testing.T) {
	for _, tt := range changeCases {
		t.Run(tt.name, func(t *testing.T) {
			root := repository(t)
			if tt.edit != nil {
				tt.edit(t, root)
			}
			dir := tt.dir
			switch dir {
			case "":
				dir = decisions
			case "ABS":
				dir = filepath.Join(root, decisions)
			}
			t.Chdir(filepath.Join(root, tt.inDir))
			got, err := Changes(dir, "main")
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Changes = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChanges_errors(t *testing.T) {
	tests := []struct {
		name   string
		base   string
		setup  func(t *testing.T, root string) string
		prefix string
	}{
		{name: "an unknown base", base: "nowhere", prefix: "fatal: bad revision 'nowhere'"},
		{name: "a base that looks like an option", base: "--output=leaked", prefix: "fatal: bad revision '--output=leaked'"},
		{name: "no repository", base: "main", setup: func(t *testing.T, _ string) string { return t.TempDir() }, prefix: "fatal: not a git repository"},
		{name: "no git", base: "main", setup: func(t *testing.T, root string) string {
			t.Setenv("PATH", "")
			return root
		}, prefix: "exec: \"git\": executable file not found"},
		{name: "a clone without the merge base", base: "origin/main", setup: func(t *testing.T, root string) string {
			write(t, root, decisions+"/"+first, "changed\n")
			commit(t, root, "more")
			run(t, root, "checkout", "-q", "main")
			write(t, root, decisions+"/0002-second.md", "more\n")
			commit(t, root, "main moves")
			clone := filepath.Join(t.TempDir(), "clone")
			run(t, root, "clone", "-q", "--depth", "1", "--branch", "feature", "file:///"+strings.TrimPrefix(filepath.ToSlash(root), "/"), clone)
			run(t, clone, "fetch", "-q", "--depth", "1", "origin", "main:refs/remotes/origin/main")
			return clone
		}, prefix: "fatal: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := repository(t)
			if tt.setup != nil {
				root = tt.setup(t, root)
			}
			t.Chdir(root)
			got, err := Changes(decisions, tt.base)
			if err == nil || !strings.HasPrefix(err.Error(), tt.prefix) || strings.Contains(err.Error(), "\n") {
				t.Fatalf("Changes = %v, %v; want one line starting %q", got, err, tt.prefix)
			}
			if _, err := os.Stat(filepath.Join(root, "leaked")); err == nil {
				t.Fatal("the base was read as an option")
			}
		})
	}
}
