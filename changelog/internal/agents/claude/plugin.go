// Package claude installs and checks the changelog plugin of Claude Code.
package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	claude       = "claude"
	pluginID     = "changelog@opinionated"
	projectScope = "--scope=project"
)

// Run runs a claude command and returns its stdout.
func Run(command *exec.Cmd) ([]byte, error) {
	stdout, err := command.Output()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		// On one line, as doctor prints one per check.
		reason := strings.Join(strings.Fields(string(exit.Stderr)), " ")
		return nil, fmt.Errorf("%s: %w: %s", strings.Join(command.Args, " "), err, reason)
	}
	return stdout, err
}

// Plugin is the plugin in the project in the current directory.
type Plugin struct {
	// Run runs a claude command and returns its stdout.
	Run func(command *exec.Cmd) ([]byte, error)
	// Manifest is the plugin.json this binary was built with.
	Manifest []byte
}

// Install installs the newest plugin, or updates it when it is installed.
func (p Plugin) Install() error {
	for _, command := range []*exec.Cmd{
		exec.Command(claude, "plugin", "marketplace", "add", "sviatsviatsviat/opinionated", projectScope),
		exec.Command(claude, "plugin", "install", pluginID, projectScope),
		// The command above leaves an installed plugin at its version.
		exec.Command(claude, "plugin", "update", pluginID, projectScope),
	} {
		if _, err := p.Run(command); err != nil {
			return err
		}
	}
	return nil
}

// Version returns the version in the manifest, which the plugin and this binary
// share.
func (p Plugin) Version() (string, error) {
	var manifest struct{ Version string }
	err := json.Unmarshal(p.Manifest, &manifest)
	return manifest.Version, err
}

// Check returns the version of the plugin Claude Code loads here. An error tells
// how to fix the setup.
func (p Plugin) Check() (string, error) {
	own, err := p.Version()
	if err != nil {
		return "", err
	}
	list, err := p.Run(exec.Command(claude, "plugin", "list", "--json"))
	if err != nil {
		return "", fmt.Errorf("the Claude Code plugin cannot be checked (%w); make sure that claude runs, then use: changelog install claude", err)
	}
	var plugins []struct {
		ID, Version, Scope, ProjectPath string
		Enabled                         bool
	}
	if err := json.Unmarshal(list, &plugins); err != nil {
		return "", fmt.Errorf("the Claude Code plugin cannot be checked (claude plugin list --json: %w); update Claude Code", err)
	}
	for _, plugin := range plugins {
		if plugin.ID != pluginID || !isHere(plugin.ProjectPath) {
			continue
		}
		// Of several installs Claude Code loads the first.
		switch {
		case !plugin.Enabled:
			return "", errors.New("the Claude Code plugin is disabled; enable it with: claude plugin enable " + pluginID)
		case plugin.Version != own:
			return "", fmt.Errorf("the Claude Code plugin is %s but changelog is %s; update changelog, then the plugin with: claude plugin update %s --scope=%s", plugin.Version, own, pluginID, plugin.Scope)
		}
		return plugin.Version, nil
	}
	return "", errors.New("the Claude Code plugin is not installed for this directory; install it with: changelog install claude")
}

func isHere(path string) bool {
	// An install for all projects has no path.
	if path == "" {
		return true
	}
	// Claude Code can list the installs of other projects as enabled too.
	project, err := os.Stat(path)
	if err != nil {
		return false
	}
	here, err := os.Stat(".")
	return err == nil && os.SameFile(project, here)
}
