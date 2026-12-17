package main

import (
	"io"

	"github.com/sviatsviatsviat/opinionated/go/internal/analyzercmd"
	"github.com/sviatsviatsviat/opinionated/go/solemember"
)

func run(args []string, stdout, stderr io.Writer) int {
	return analyzercmd.Run(solemember.Analyzer, args, stdout, stderr)
}
