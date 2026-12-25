// Package git asks git what a branch changed in the directory of the records.
package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Change is a file of the directory that the branch changed or deleted.
type Change struct {
	// Name is the name of the file in the directory.
	Name    string
	Deleted bool
}

// Changes returns the files in dir that the working tree changed or deleted
// since it left base, but not those it added. dir need not exist.
func Changes(dir, base string) ([]Change, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	// Git runs where something exists, since a deleted directory is a change.
	root := abs
	for {
		if info, err := os.Stat(root); err == nil && info.IsDir() {
			break
		}
		root = filepath.Dir(root)
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return nil, err
	}
	//nolint:gosec // G204: base follows --end-of-options, so git reads it as a revision
	command := exec.Command("git", "diff", "--name-status", "--no-renames", "-z", "--relative", "--merge-base", "--end-of-options", base, "--", filepath.ToSlash(rel))
	command.Dir = root
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return nil, failure(root, err, stderr.String())
	}
	return parse(stdout.String(), filepath.ToSlash(rel))
}

func failure(root string, err error, stderr string) error {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return err
	}
	// Outside a repository git diff compares two files and complains about its options.
	probe := exec.Command("git", "rev-parse", "--git-dir")
	probe.Dir = root
	var probeErr bytes.Buffer
	probe.Stderr = &probeErr
	if probe.Run() != nil {
		stderr = probeErr.String()
	}
	if line, _, _ := strings.Cut(strings.TrimSpace(stderr), "\n"); line != "" {
		return errors.New(line)
	}
	return fmt.Errorf("git diff failed: %w", err)
}

func parse(output, rel string) ([]Change, error) {
	prefix := rel + "/"
	if rel == "." {
		prefix = ""
	}
	if output == "" {
		return nil, nil
	}
	var changes []Change
	fields := strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
	if len(fields)%2 != 0 {
		return nil, fmt.Errorf("unexpected output of git diff: %q", output)
	}
	for i := 0; i < len(fields); i += 2 {
		status, path := fields[i], fields[i+1]
		name, found := strings.CutPrefix(path, prefix)
		if !found || strings.Contains(name, "/") || status == "A" {
			continue
		}
		changes = append(changes, Change{Name: name, Deleted: status == "D"})
	}
	return changes, nil
}
