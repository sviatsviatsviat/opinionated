package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/commentsize"
	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/internal/analyzercmd"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(commentsize.Analyzer, args, stdout, stderr)
}
