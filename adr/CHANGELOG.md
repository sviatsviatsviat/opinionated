# Changelog

All notable user-visible changes to adr are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project intends to use [Semantic Versioning](https://semver.org/). Releases are tagged `adr/vX.Y.Z` and their headings read `## [vX.Y.Z] - YYYY-MM-DD`.

## [Unreleased]

### Added

- `adr check` prints each problem of the architecture decision records in `docs/decisions` as `<file>:<line>: <problem>` and exits 1 when there is any; it prints nothing when all is right or there are no records. A problem of a file name or of the numbering has no line.
- A line of its own under the title, `Supersedes ADR-0002`, says that a record replaces an older one, and `check` reports such a line that names a record that does not exist or is not older. The same words in a sentence, and a `Status:` line, count for nothing.
- `--dir` sets the directory of the records before any command, `docs/decisions` by default. `adr version` prints the version and `adr help [<command>]` explains a command. Any error prints `adr: error: ...` to stderr and exits 1.
- `check` requires a record to be a file named `NNNN-title-with-dashes.md`, numbered from 0001 without a gap or a repeat, with a `#` title and, in this order, the sections of MADR 4.0.0 minimal plus `## Pros and Cons of the Options`.
- `check` requires at least two considered options, each with a `Good, because` and a `Bad, because` argument under the pros and cons, and a `Chosen option: "<option>", because <why>` outcome that names one of them. A record may have no unfilled placeholder, no reference to a record that does not exist and no reference to source code.
- `adr check git <base>` does what `adr check` does and also warns on stderr, as `adr: warning: <file>: ...`, of each record that the base has and the branch changed or deleted, uncommitted changes included. A warning does not change the exit code.
- `adr check git` does not report a record the branch adds, what others merged into the base since, or files that are not records. An unknown base, a clone without the merge base, no repository and no git are errors with exit 1 and the first line of git's message.
