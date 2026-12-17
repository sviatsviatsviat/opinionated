package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/go/internal/analyzercmd"
	"github.com/sviatsviatsviat/opinionated/go/noconcat"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(noconcat.Analyzer, args, stdout, stderr)
}
