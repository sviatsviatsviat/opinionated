// Command commentsize lists the comments that the commentsize linter rejects,
// without building the custom golangci-lint.
//
// Usage:
//
//	go run github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd/commentsize@latest [dir]
//
// It exits 1 on findings and 2 on usage or load errors. There is no fix.
package main
