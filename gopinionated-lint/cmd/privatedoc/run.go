package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/internal/analyzercmd"
	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/privatedoc"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(privatedoc.Analyzer, args, stdout, stderr)
}
