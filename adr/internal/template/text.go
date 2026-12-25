// Package template holds the template of a new decision record.
package template

import (
	_ "embed"
	"strings"
)

//go:embed template.md
var file string

// Text is the template: the record as `adr new` writes it, before it is filled
// in. Its lines end in LF, even when a Windows checkout made the file CRLF.
var Text = strings.ReplaceAll(file, "\r\n", "\n")
