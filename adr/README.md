# adr

A small CLI for the architecture decision records (ADRs) of a project, for coding agents: the Go module `github.com/sviatsviatsviat/opinionated/adr`, released under the tags `adr/vX.Y.Z`.

Agents write a decision record wrong in small ways: a number that repeats or skips, a missing section, a chosen option that is not one of the options, a placeholder left in the text. `adr` reads the records as Markdown defines them, so headings in code fences and comments are not mistaken for structure, and tells what is wrong.

## Install

With Go, install from source:

```sh
go install github.com/sviatsviatsviat/opinionated/adr@latest
```

## Commands

`--dir` sets the directory of the records before any command; it defaults to `docs/decisions`. A directory that does not exist has no records. Any error, invalid usage included, prints `adr: error: ...` to stderr and exits 1.

`check` prints each problem as `<file>:<line>: <problem>` and exits 1 when there is any; it prints nothing when all is right or there are no records. It needs no git. A problem of a file name or of the numbering has no line, and one of the whole record is on line 1. A record is a file named `NNNN-title-with-dashes.md`; a directory, a link and a file of another name are reported. It reports:

- a number that two files have, and a number below the highest one that no file has;
- a record that does not start with a `#` title, or lacks one of the sections `## Context and Problem Statement`, `## Considered Options`, `## Decision Outcome` and `## Pros and Cons of the Options`, or has them in another order; the heading line must be exactly that;
- fewer than two considered options, an option without its `###` part under the pros and cons, a part for no option, and an option without a `Good, because` and a `Bad, because` argument;
- an outcome that does not say `Chosen option: "<option>", because <why>`, or whose option is not one of the considered options;
- an unfilled placeholder such as `{argument}` and an unfilled `…` list item, as the template of MADR leaves them;
- a reference `ADR-0009` or `ADR 0009` to a record that does not exist;
- a reference to source code, such as `src/app/store.ts`, `main.py:42` or `src/control/`: a record says what was decided and why, and a path goes stale.

Comments, code spans and code blocks hold no structure, and no placeholder or record reference; a source reference in code is still reported, a technology name such as `Node.js` is not.

```console
$ adr check
docs/decisions: number 0001 is missing
docs/decisions/0002-move-sessions.md:1: missing "## Decision Outcome"
docs/decisions/0002-move-sessions.md:21: option "Files" needs a "Bad, because" argument
```

A line of its own under the title says that a record replaces an older one. `check` reports such a line that names a record that does not exist or that is not older. The same words in a sentence count for nothing, and so does a `Status:` line: a record is never edited once it is accepted.

```md
# Move sessions to a database

Supersedes ADR-0002

## Context and Problem Statement
```

`check git <base>` does what `check` does and also compares the records with `<base>`, such as `origin/main`, which is required: `adr` guesses none. It warns of each record that the base has and the branch changed or deleted, uncommitted changes included, as `adr: warning: <file>: ...` on stderr; a warning does not change the exit code, and findings of the format still exit 1. The branch is compared with the commit where it left the base, so what others merged since is not reported, and a record that the branch adds is a draft and is not reported either. Files that are not records are ignored. It runs `git diff --name-status --no-renames -z --relative --merge-base --end-of-options <base> -- <dir>`, run from the nearest existing directory of <dir>, so a renamed record counts as a deleted one. An unknown base, a clone without the history up to the merge base (CI needs `fetch-depth: 0`), a directory outside a git repository and a missing git are errors with exit 1 and the first line of git's message, never an empty result. Only this command needs git.

```console
$ adr check git origin/main
adr: warning: docs/decisions/0001-store-sessions.md: the branch changed an accepted decision record, which may alter a decision without a new one
```

`version` prints the version of `adr` as `vX.Y.Z`; a binary built between releases prints the last one. `help [<command>]` prints what `<command> --help` does, or an overview of all commands.

## Development

Run these from the repository root:

- `./adr/scripts/check.sh` is the full check: tests, vet, lint with the `gopinionated-lint` plugins, `deadcode`, `deadexport`, `cohesion` and `jscpd`, and `changelog check` on the changelog. It prints nothing on success, except the `commentchurn` warnings, which do not fail it. It needs `origin/main`.
- `./adr/scripts/doctor.sh` tells whether the tools the check and the contribution workflow need are installed; it installs none.
- `./adr/scripts/build.sh` builds `adr/adr`, the binary, to try it by hand.

`plugin/.claude-plugin/plugin.json` holds the version of the tool, which `adr version` prints.

## Changelog

[CHANGELOG](CHANGELOG.md)

## License

[Apache 2.0](../LICENSE). The binary includes these libraries, all under the MIT License:

- [Kong](https://github.com/alecthomas/kong) parses the command line.
- [goldmark](https://github.com/yuin/goldmark) parses Markdown.
