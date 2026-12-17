package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/internal/analyzercmd"
	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/noconcat"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(noconcat.Analyzer, args, stdout, stderr)
}
