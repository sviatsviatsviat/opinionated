# Changelog

All notable user-visible changes to gopinionated-lint are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project intends to use [Semantic Versioning](https://semver.org/). Releases are tagged `gopinionated-lint/vX.Y.Z` and their headings read `## [vX.Y.Z] - YYYY-MM-DD`.

## [Unreleased]

## [v0.1.0] - 2026-12-17

### Added

- The golangci-lint module plugins `classfile`, `noconcat`, `commentsize`, `privatedoc`, `testpair` and `solemember`, each with a command of its name under `cmd/` that reports its findings without a custom golangci-lint; the commands of `classfile`, `noconcat` and `privatedoc` take `-fix`. The commands exit 1 on findings and 2 on usage or load errors.
- Each release attaches `custom-gcl`, golangci-lint with the six plugins, for linux and darwin on amd64 and arm64 and windows on amd64, as `custom-gcl_vX.Y.Z_<os>_<arch>.tar.gz` or `.zip` archives with a `sha256sums.txt`.
- The `cohesion` command reports cohesive units that do not live in a file of their own and moves them with `-fix`; `-min-helpers` and `-min-lines` set the limits from which a unit needs that file, and `-cross` adds exported funcs that one func of another package alone uses.
- The `deadexport` command reports exported names that no non-test code uses, and funcs, consts and vars that only their own package uses, over a whole module.
- The `commentchurn` command warns about comments changed since `origin/main` where the code did not, as GitHub annotations when `GITHUB_ACTIONS` is `true`; it exits 2 when it cannot compare.
