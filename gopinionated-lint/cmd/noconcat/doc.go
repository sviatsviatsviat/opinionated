// Command noconcat reports and repairs string concatenation, the rule that the
// noconcat linter in package noconcat enforces.
//
// Usage:
//
//	go run github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd/noconcat@latest [-fix] [dir]
//
// The module in dir, "." by default, is checked, its test files included.
// Without -fix the command prints the findings as file:line:column: message and
// exits 1 when there are any. With -fix it applies the fixes of the analyzer,
// formats the changed files, repeats until nothing changes, prints what is left
// and exits 1 if anything is. Generated files are ignored. Usage errors and a
// module that does not load exit 2.
package main
