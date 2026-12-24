# changelog

A small CLI to read and check a [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) file by meaning, for coding agents: the Go module `github.com/sviatsviatsviat/opinionated/changelog`, released under the tags `changelog/vX.Y.Z`.

Agents get a changelog wrong in small ways: an entry under a released version, a second `### Added`, a heading that is not `## [X.Y.Z] - YYYY-MM-DD`. `changelog` reads the sections, kinds and entries as Markdown defines them, so headings in code fences and comments are not mistaken for structure, and tells what is wrong.

## Install

```sh
go install github.com/sviatsviatsviat/opinionated/changelog@latest
```

## Commands

`--file` sets the changelog's path before any command; it defaults to `CHANGELOG.md` in the current directory. Any error, invalid usage included, prints `changelog: error: ...` to stderr and exits 1.

`show [<version>]` prints the body of a section, Unreleased by default, without its heading and trailing link definitions. Each entry's list marker is replaced with its number, `1.`, `2.`, restarting in every kind, so that an entry can be named by number; nothing else changes. `--raw` prints the body as written, for release notes. An empty section prints nothing and an absent one is an error. The version ignores case and a leading `v`.

```sh
changelog show
changelog show v0.1.0 --raw
```

`check` prints each problem as `CHANGELOG.md:<line>: <problem>` and exits 1 when there is any; it prints nothing when the file is right. It reports:

- a first section that is not `## [Unreleased]`;
- a section heading that is not `## [X.Y.Z] - YYYY-MM-DD` with a SemVer version and a real date, or that does not use the `v` prefix the oldest release uses;
- a release without entries, or not older than the release above it;
- a `###` heading that is not one of Added, Changed, Deprecated, Removed, Fixed and Security, or that repeats in a section.

The problems of the two flags below have no line: `<file>: <problem>`. `--package-json=<path>` also requires the `version` of that file to equal the newest release; before the first release there is nothing to compare. `--git-tags=<prefix>`, such as `v` or `yeslint/v`, or empty for bare `1.0.0` tags, also requires a release section for every tag reachable from `HEAD` that is the prefix and a SemVer version; git runs in the changelog's directory, and a git failure is an error.

```sh
changelog check --package-json=package.json --git-tags=v
```

## Development

Run these from the repository root:

- `./changelog/scripts/check.sh` is the full check: tests, vet, lint with the `gopinionated-lint` plugins, `deadcode`, `deadexport`, `cohesion` and `jscpd`. It prints nothing on success, except the `commentchurn` warnings, which do not fail it. It needs `origin/main`.
- `./changelog/scripts/doctor.sh` tells whether the tools the check and the contribution workflow need are installed; it installs none.
- `./changelog/scripts/build.sh` builds `changelog/changelog`, the binary, to try it by hand.

## Changelog

[CHANGELOG](CHANGELOG.md)
