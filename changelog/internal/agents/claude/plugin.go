// Package claude installs and checks the changelog plugin of Claude Code.
package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	claude         = "claude"
	pluginID       = "changelog@opinionated"
	projectScope   = "--scope=project"
	repository     = "sviatsviatsviat/opinionated"
	marketplace    = "opinionated"
	marketplaceTag = "marketplace/v"
	toolTag        = "changelog/v"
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
	// Marketplace is the first version of the marketplace that offers the plugin
	// at the version of this binary.
	Marketplace int
	// IsOlder tells whether a version is older than another.
	IsOlder func(version, than string) bool
	// ReadSettings returns .claude/settings.json of the project, or an error that
	// is fs.ErrNotExist when there is none.
	ReadSettings func() ([]byte, error)
}

// Install installs the plugin from the marketplace this binary requires, or
// from a newer pin or another source of the project, which stay as they are.
func (p Plugin) Install() error {
	source, err := p.marketplaceSource()
	if err != nil {
		return err
	}
	if strings.HasPrefix(source, "-") {
		return fmt.Errorf(".claude/settings.json: the source of the opinionated marketplace starts with \"-\": %q", source)
	}
	var commands []*exec.Cmd
	if source != "" {
		//nolint:gosec // G204: the source is built into this binary or, from the settings of this project, does not start with a dash
		commands = append(commands, exec.Command(claude, "plugin", "marketplace", "add", source, projectScope))
	}
	commands = append(commands,
		exec.Command(claude, "plugin", "install", pluginID, projectScope),
		// The command above leaves an installed plugin at its version.
		exec.Command(claude, "plugin", "update", pluginID, projectScope))
	for _, command := range commands {
		if _, err := p.Run(command); err != nil {
			return err
		}
	}
	return nil
}

func (p Plugin) marketplaceSource() (string, error) {
	// What claude plugin marketplace add takes: the pin of the project if it
	// stays, else the marketplace this binary requires. Empty: add nothing.
	required := fmt.Sprintf("%s@%s%d", repository, marketplaceTag, p.Marketplace)
	settings, err := p.ReadSettings()
	if errors.Is(err, fs.ErrNotExist) {
		return required, nil
	}
	if err != nil {
		return "", err
	}
	var parsed struct {
		ExtraKnownMarketplaces map[string]struct {
			Source struct{ Source, Repo, URL, Path, Ref string }
		}
	}
	if err := json.Unmarshal(settings, &parsed); err != nil {
		return "", fmt.Errorf(".claude/settings.json: %w", err)
	}
	pin, ok := parsed.ExtraKnownMarketplaces[marketplace]
	source := pin.Source
	switch {
	case !ok:
		return required, nil
	case source.Source == "github" && source.Repo == repository:
		if !p.keeps(source.Ref) {
			return required, nil
		}
		return withRef(repository, "@", source.Ref), nil
	// Another source is the project's choice. It is added again, as a colleague
	// has only the settings, and a source this code cannot spell is left to claude.
	case source.Source == "github":
		return withRef(source.Repo, "@", source.Ref), nil
	case source.Source == "git":
		return withRef(source.URL, "#", source.Ref), nil
	case source.Source == "url":
		return source.URL, nil
	case source.Source == "directory":
		return source.Path, nil
	}
	return "", nil
}

func withRef(source, separator, ref string) string {
	if ref == "" {
		return source
	}
	return fmt.Sprintf("%s%s%s", source, separator, ref)
}

func (p Plugin) keeps(ref string) bool {
	// A marketplace version not older than the required one stays, and so does
	// a ref that is none of our tags, such as a branch.
	switch {
	case ref == "" || strings.HasPrefix(ref, toolTag):
		return false
	case strings.HasPrefix(ref, marketplaceTag):
		version, err := strconv.Atoi(strings.TrimPrefix(ref, marketplaceTag))
		return err != nil || version >= p.Marketplace
	}
	return true
}

// Version returns the version in the manifest, which the plugin and this binary
// share.
func (p Plugin) Version() (string, error) {
	var manifest struct{ Version string }
	err := json.Unmarshal(p.Manifest, &manifest)
	return manifest.Version, err
}

// Check describes the plugin Claude Code loads here. A plugin newer than
// changelog passes and says so. An error tells how to fix the setup.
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
		case plugin.Version == own:
			return plugin.Version, nil
		case p.IsOlder(plugin.Version, own):
			otherScope := ""
			if plugin.Scope != "project" {
				otherScope = fmt.Sprintf(", then: claude plugin update %s --scope=%s", pluginID, plugin.Scope)
			}
			return "", fmt.Errorf("the Claude Code plugin is %s but changelog is %s; use: changelog install claude%s", plugin.Version, own, otherScope)
		}
		return fmt.Sprintf("%s, newer than changelog %s, which can be updated", plugin.Version, own), nil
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
