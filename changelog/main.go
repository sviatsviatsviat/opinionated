// Command changelog shows and checks Keep a Changelog files.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/alecthomas/kong"
)

const description = `changelog — show and check a Keep a Changelog file.

Exit codes:

	0  success
	1  invalid usage, a command error or findings of check`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, gitTags))
}

func run(args []string, stdout, stderr io.Writer, tags func(dir string) ([]string, error)) int {
	a := &app{stdout: stdout, tags: tags}
	helped := false
	parser := kong.Must(a,
		kong.Name("changelog"),
		kong.Description(description),
		kong.Writers(stdout, stderr),
		kong.Bind(a),
		// Kong keeps parsing after --help, so remember it instead of exiting.
		kong.Exit(func(int) { helped = true }),
	)
	parsed, err := parser.Parse(args)
	if helped {
		return 0
	}
	if err == nil {
		err = parsed.Run()
	}
	if err != nil {
		// Not FatalIfErrorf: Kong exits with 80 on a parse error.
		parser.Errorf("%v", err)
		return 1
	}
	if a.failed {
		return 1
	}
	return 0
}

func gitTags(dir string) ([]string, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("git", "tag", "--merged", "HEAD")
	cmd.Dir = dir
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git tag --merged HEAD: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.Fields(string(out)), nil
}
