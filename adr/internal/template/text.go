// Package template holds the template of a new decision record.
package template

import _ "embed"

// Text is the template: the record as `adr new` writes it, before it is filled in.
//
//go:embed template.md
var Text string
