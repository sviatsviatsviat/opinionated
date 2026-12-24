// Package claude keeps the changelog skill of Claude Code in a project.
package claude

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed skill.md
var skill string

// SkillPath is where the skill is installed, relative to the project.
const SkillPath = ".claude/skills/changelog/SKILL.md"

// Install writes the skill, replacing an existing file.
func Install() error {
	if err := os.MkdirAll(filepath.Dir(SkillPath), 0o750); err != nil {
		return err
	}
	file, err := os.Create(SkillPath)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(file, skill)
	return errors.Join(err, file.Close())
}

// Check tells whether the installed skill is the one Install writes.
func Check() (bool, error) {
	installed, err := os.ReadFile(SkillPath)
	if err != nil {
		return false, err
	}
	// Git may check the file out with CRLF.
	return strings.ReplaceAll(string(installed), "\r\n", "\n") == skill, nil
}
