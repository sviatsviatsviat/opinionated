// Command testpair lists the test files that the testpair linter rejects,
// without building the custom golangci-lint.
//
// Usage:
//
//	go run github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd/testpair@latest [dir]
//
// It exits 1 on findings and 2 on usage or load errors. There is no fix.
package main
