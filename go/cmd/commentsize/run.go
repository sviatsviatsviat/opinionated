package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/go/commentsize"
	"github.com/sviatsviatsviat/opinionated/go/internal/analyzercmd"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(commentsize.Analyzer, args, stdout, stderr)
}
