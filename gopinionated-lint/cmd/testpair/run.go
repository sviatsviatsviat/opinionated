package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/internal/analyzercmd"
	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/testpair"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(testpair.Analyzer, args, stdout, stderr)
}
