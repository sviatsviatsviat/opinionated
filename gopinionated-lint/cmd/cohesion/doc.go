// Command cohesion reports and repairs cohesive units that do not live in a file
// of their own, as package cohesion defines them.
//
// Usage:
//
//	go run github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd/cohesion@latest [-fix] [-cross] [-min-helpers n] [-min-lines n] [dir]
//
// The module in dir, "." by default, is checked. Without -fix the command
// prints the findings as file:line:column: message and exits 1 when there are
// any. With -fix it moves the declarations of each unit into its file, as
// package internal/mover does, prints what is left and exits 1 if anything is:
// a unit that touches a file with a build constraint stays for a manual move.
// The exported funcs that one func of another package alone uses are findings
// only with -cross, and are never moved. Usage errors and a module that does
// not load exit 2.
package main
