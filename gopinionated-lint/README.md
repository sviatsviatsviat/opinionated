# gopinionated-lint

Go linters and module-wide static analyzers: the Go module `github.com/sviatsviatsviat/opinionated/gopinionated-lint`, released under the tags `gopinionated-lint/vX.Y.Z`.

## Linters

Each is a [golangci-lint module plugin](https://golangci-lint.run/plugins/module-plugins/) and a standalone command with the same name.

| Linter | Reports | Command fixes |
|---|---|---|
| `classfile` | a class (a struct type with methods) that does not live with its methods in a file named after it, or shares that file with another type | yes |
| `noconcat` | a string concatenated instead of formatted, built with `strings.Builder` or written as a raw literal | yes |
| `commentsize` | a comment with more than 30 words of prose | no |
| `privatedoc` | a comment on an unexported declaration | yes |
| `testpair` | a test file with tests that is not named after a source file beside it | no |
| `solemember` | a file with one member that is not named after it | no |

## Module analyzers

These read a whole module at once, which a golangci-lint analyzer cannot, so they are commands only.

| Command | Reports |
|---|---|
| `cohesion` | a cohesive unit, a func with the helpers only it uses, that does not live in a file of its own; `-fix` moves it |
| `deadexport` | an exported name that no non-test code uses, and a func, const or var that only its own package uses |
| `commentchurn` | comments changed since `origin/main` where the code did not, as warnings that never fail |

## Use

Run a command on the module in the current directory:

```sh
go run github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd/deadexport@latest .
```

Each command's `go doc` gives its flags and exit codes, for example `go doc github.com/sviatsviatsviat/opinionated/gopinionated-lint/cmd/cohesion`.

golangci-lint runs module plugins only from a binary built with them, `custom-gcl`. Each release attaches one for Linux, macOS and Windows: golangci-lint at the version in [.custom-gcl.yml](.custom-gcl.yml) with all six linters, in `custom-gcl_vX.Y.Z_<os>_<arch>` archives with a `sha256sums.txt`. Like golangci-lint, it needs a Go toolchain to load the code it lints. golangci-lint is GPL-3.0, so the binary is too; its archive holds both licenses, and its source is the `gopinionated-lint/vX.Y.Z` tag of this repository and golangci-lint at that version.

To combine the linters with other plugins or another golangci-lint version, build the binary with `golangci-lint custom` from a `.custom-gcl.yml` that lists each plugin, with the version of a `gopinionated-lint/vX.Y.Z` tag, without `gopinionated-lint/`:

```yaml
version: v2.15.0
name: custom-gcl
destination: ./bin
plugins:
  - module: github.com/sviatsviatsviat/opinionated/gopinionated-lint
    import: github.com/sviatsviatsviat/opinionated/gopinionated-lint/classfile
    version: v0.1.0
```

Either way, enable the linters in `.golangci.yml` and lint with `custom-gcl run ./...`:

```yaml
version: "2"
linters:
  enable:
    - classfile
  settings:
    custom:
      classfile:
        type: module
```

## Development

Run these from the repository root:

- `./gopinionated-lint/scripts/check.sh` is the full check: tests, vet, lint with the module's own linters, `deadcode`, `deadexport`, `cohesion` and `jscpd`. It prints nothing on success, except the `commentchurn` warnings, which do not fail it. It needs `origin/main`.
- `./gopinionated-lint/scripts/doctor.sh` tells whether the tools the check and the contribution workflow need are installed; it installs none.
- `./gopinionated-lint/scripts/build.sh` builds `gopinionated-lint/bin/custom-gcl`, golangci-lint with this module's plugins, to try them by hand.

## Changelog

[CHANGELOG](CHANGELOG.md)
