# Changelog

All notable user-visible changes to adr are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project intends to use [Semantic Versioning](https://semver.org/). Releases are tagged `adr/vX.Y.Z` and their headings read `## [vX.Y.Z] - YYYY-MM-DD`.

## [Unreleased]

## [v0.1.0] - 2026-12-25

### Added

- `adr check` prints each problem of the architecture decision records in `docs/decisions` as `<file>:<line>: <problem>` and exits 1 when there is any; it prints nothing when all is right or there are no records. A problem of a file name or of the numbering has no line.
- A line of its own under the title, `Supersedes ADR-0002`, says that a record replaces an older one, and `check` reports such a line that names a record that does not exist or is not older. The same words in a sentence, and a `Status:` line, count for nothing.
- `--dir` sets the directory of the records before any command, `docs/decisions` by default. `adr version` prints the version and `adr help [<command>]` explains a command. Any error prints `adr: error: ...` to stderr and exits 1.
- `check` requires a record to be a file named `NNNN-title-with-dashes.md`, numbered from 0001 without a gap or a repeat, with a `#` title and, in this order, the sections of MADR 4.0.0 minimal plus `## Pros and Cons of the Options`.
- `check` requires at least two considered options, each with a `Good, because` and a `Bad, because` argument under the pros and cons, and a `Chosen option: "<option>", because <why>` outcome that names one of them. A record may have no unfilled placeholder, no reference to a record that does not exist and no reference to source code.
- `adr check git <base>` does what `adr check` does and also warns on stderr, as `adr: warning: <file>: ...`, of each record that the base has and the branch changed or deleted, uncommitted changes included. A warning does not change the exit code.
- `adr check git` does not report a record the branch adds, what others merged into the base since, or files that are not records. An unknown base, a clone without the merge base, no repository and no git are errors with exit 1 and the first line of git's message.
- `adr new <title>` creates the next numbered record from the template and prints its path, creating the directory when there is none; it names the file after the ASCII letters and digits of the title and never overwrites a file. `--supersedes=<number>` writes the `Supersedes ADR-NNNN` line and fails when that record does not exist.
- `adr list` prints the number, title and path of each record, with `superseded by 0005` where a newer record says it replaces it, separated by tabs.
- `adr show <number>` prints what a record decided: its title, `superseded by 0005` where that is so, and the Decision Outcome with its consequences. `--section=<names>` prints the sections `context`, `options`, `outcome`, `consequences` or `arguments`, and `--full` the whole record; both show `superseded by 0005` where that is so. A number is written as `2`, `0002` or `ADR-0002`.
- `adr search <query>...` prints the sections of the records that match the words as `<number> <section>: <title>`, best first, with the names that `adr show --section` takes. Matching ignores word endings and tolerates typos, as `changelog search` does. `--limit=<n>` sets the most lines, 10 by default.
- `adr install claude` installs the Claude Code plugin `adr` for the project in the current directory, with a skill that teaches the agent to read the records before it decides, to create one with `adr new` and write the draft in the file, to run `adr check` and `adr check git`, never to edit an accepted record and to supersede it whole by a newer one.
- `adr install claude` pins the marketplace `opinionated` in `.claude/settings.json` to `marketplace/vN`, the version this `adr` requires. A pin to a newer marketplace version stays, as do pins to any other ref, such as a branch or a fork; an older pin, none and a pin to a `changelog/v*` tag move to the required one. It fails on a `.claude/settings.json` that is not JSON.
- `adr doctor` prints one line per check, `ok` or `FAIL` with the fix, and exits 1 when any fails: the records of `--dir` pass `check` (no records is fine), `adr` is on the `PATH`, and the Claude Code plugin is installed for the current directory, enabled and not older than `adr`. A newer plugin passes, and the line says that `adr` can be updated.
- `install.sh` installs `adr` from a GitHub release on Linux and macOS without Go, after checking it against the release's `sha256sums.txt`. `ADR_VERSION` picks the release and `ADR_INSTALL_DIR` the directory.
- `adr install claude` fails with exit 1, before it runs `claude`, when the marketplace source in `.claude/settings.json` starts with `-`, as `claude` would read it as an option.
- Releases attach binaries for Linux, macOS and Windows, with the licenses of what they contain and a `sha256sums.txt`.
- Before `adr` is added to a project that has `changelog`, update `changelog` to 0.4.0 or later: 0.3.0 and earlier move the pin of the marketplace back to their own release when they install their plugin, and that marketplace has no `adr`.
