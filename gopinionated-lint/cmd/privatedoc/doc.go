// Command privatedoc lists the comments that the privatedoc linter rejects,
// test files included.
//
// Usage:
//
//	go run github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd/privatedoc@latest [-fix] [dir]
//
// With -fix it deletes the prose and keeps the directives. It exits 1 on
// findings and 2 on usage or load errors.
package main
