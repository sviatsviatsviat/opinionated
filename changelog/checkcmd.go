package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/opinionated/changelog/internal/keepachangelog"
)

type checkCmd struct {
	PackageJSON *string `help:"path of a package.json whose version must equal the newest release"`
	GitTags     *string `help:"tag prefix, such as v or yeslint/v, empty for bare tags: every tag of it reachable from HEAD must have a release section"`
}

func (c checkCmd) Run(a *app) error {
	source, err := os.ReadFile(a.File)
	if err != nil {
		return err
	}
	changelog := keepachangelog.Parse(source)
	var report strings.Builder
	write(&report, a.File, keepachangelog.Check(changelog))
	if c.PackageJSON != nil {
		if *c.PackageJSON == "" {
			return errors.New("--package-json must not be empty")
		}
		data, err := os.ReadFile(*c.PackageJSON)
		if err != nil {
			return err
		}
		var pkg struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(data, &pkg); err != nil {
			return fmt.Errorf("%s: %w", *c.PackageJSON, err)
		}
		write(&report, *c.PackageJSON, keepachangelog.CheckVersion(changelog, pkg.Version))
	}
	if c.GitTags != nil {
		tags, err := a.tags(filepath.Dir(a.File))
		if err != nil {
			return err
		}
		write(&report, a.File, keepachangelog.CheckTags(changelog, *c.GitTags, tags))
	}
	a.failed = report.Len() > 0
	_, err = fmt.Fprint(a.stdout, report.String())
	return err
}

func (checkCmd) Help() string {
	return `Print each problem as <file>:<line>: <problem>, and exit 1 when there is any. The problems of --package-json and --git-tags have no line: <file>: <problem>.

The first section must be "## [Unreleased]". Every other must be "## [X.Y.Z] - YYYY-MM-DD", with the v prefix of the oldest release on all of them, have an entry and be older than the section above it. Each ### must be one of Added, Changed, Deprecated, Removed, Fixed and Security, once in a section.`
}

func write(out *strings.Builder, file string, findings []keepachangelog.Finding) {
	for _, f := range findings {
		if f.Line == 0 {
			fmt.Fprintf(out, "%s: %s\n", file, f.Message)
		} else {
			fmt.Fprintf(out, "%s:%d: %s\n", file, f.Line, f.Message)
		}
	}
}
