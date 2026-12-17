package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/go/internal/analyzercmd"
	"github.com/sviatsviatsviat/opinionated/go/privatedoc"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(privatedoc.Analyzer, args, stdout, stderr)
}
