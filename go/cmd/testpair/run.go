package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/go/internal/analyzercmd"
	"github.com/sviatsviatsviat/opinionated/go/testpair"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(testpair.Analyzer, args, stdout, stderr)
}
