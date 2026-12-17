package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/internal/analyzercmd"
	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/solemember"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(solemember.Analyzer, args, stdout, stderr)
}
