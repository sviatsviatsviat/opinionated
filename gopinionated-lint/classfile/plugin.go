package classfile

import (
	"github.com/golangci/plugin-module-register/register"

	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/internal/modplugin"
)

func init() {
	modplugin.Register(analyzer, register.LoadModeSyntax)
}
