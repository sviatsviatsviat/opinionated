package commentsize_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sviatsviatsviat/opinionated/gopinionated-lint/commentsize"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), commentsize.Analyzer, "a")
}
