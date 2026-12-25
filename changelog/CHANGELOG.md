# Changelog

All notable user-visible changes to changelog are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project intends to use [Semantic Versioning](https://semver.org/). Releases are tagged `changelog/vX.Y.Z` and their headings read `## [vX.Y.Z] - YYYY-MM-DD`.

## [Unreleased]

### Added

- `edit <kind> <n> --replace <old> --with <new>` replaces a part of an Unreleased entry instead of all of it. The old text must occur exactly once in the entry, as written in the file, otherwise nothing changes and the error says how often it was found, with the entry the number names; an empty `--with` deletes it. `-` reads the entry, `--replace` or `--with` from stdin, for text with backticks, but only one of them.
- `show --kind=<kind> --entry=<n>` prints one entry, as `<n>. <text>`, or with `--raw` its text without the list marker, which `edit` reads from stdin as it is when the entry is one line. A number that does not exist is an error; `--entry` without `--kind` too. Continuation lines and nested content come as written.
- `add` and `edit` print a warning to stderr when the entry they leave is longer than 400 characters, advising to split it into entries that each say one change or one step the user must take, and still write it and exit 0. The limit is fixed. The skill says to give each step of a migration its own entry.

### Changed

- **Breaking:** every `edit` and `remove` requires `--expect <text>`, text the entry must contain, as written in the file. A number that shifted after an earlier removal used to change or remove another entry and exit 0; now the command fails, changes nothing and shows the entry the number names. Add `--expect` with a distinctive part of the entry to every such call, `edit --replace` included.
- `add` and `edit` print the entry as it is now, as `<kind> <n>: <text>`, and `remove` the one that is gone, as `removed <kind> <n>: <text>`, on stdout. The text is on one line, cut to 72 characters with `…`, and `n` is the number for the next `edit` or `remove`, so `show` is not needed to find it. These commands printed nothing before: a script that expects empty output from them must change.
- **Breaking:** `check` reports an entry under Unreleased that repeats an earlier entry of its kind, as `entry 2 under Added repeats entry 1`, so a file with such a repeat now fails. Remove the repeat with `remove`; releases are not checked.

### Fixed

- `add` refuses an entry whose text is already under the same kind of Unreleased, exits 1, changes nothing and names the existing one, as `the entry is already there as added 1: First entry.`. It used to add it again, so a command that was run twice left the entry twice. The same text under another kind or in a release is still accepted.

## [v0.2.1] - 2026-12-24

### Fixed

- `install claude` installs the plugin of the same version as `changelog` and pins its release in `.claude/settings.json`. It used to install the newest plugin, whose skill can name commands an older `changelog` lacks, and to drop a pin the project had. When the versions differ, `doctor` now says to run `install claude`, and names the command for a copy in another scope.

## [v0.2.0] - 2026-12-24

### Added

- The `version` command prints the version of `changelog`, and `help` explains a command, or without one gives an overview, as `--help` does. The overview now shows the typical use.
- `show --kind` prints only one kind of a section, such as `changelog show --kind=added`.
- `check npm` also reports when the version in the `package.json` next to the changelog is not that of the newest release.

## [v0.1.0] - 2026-12-24

### Added

- The `show` command prints the body of a section, Unreleased by default, with its entries numbered 1., 2., ... in every kind so that one can be named by number, or as written with `--raw` for release notes.
- The `check` command reports where a changelog does not follow Keep a Changelog: the sections, their headings, versions, dates, order and entries, and the kinds of change. A withdrawn release may be marked `[YANKED]` after its date. It exits 1 on findings.
- The `init` command creates a changelog with a header and an empty Unreleased section, and refuses to touch an existing file.
- The `add` command appends an entry as the last one of its kind under Unreleased, with the list marker of that kind, creating the kind in the canonical order and the Unreleased section when they are missing. `-` reads the entry from stdin, which avoids shell quoting of backticks.
- The `edit` and `remove` commands change or delete an Unreleased entry by the number `show` prints; removing the last entry of a kind removes its heading too, unless other content is under it.
- The `release` command turns Unreleased into a release dated today, keeping an empty Unreleased above it. It refuses a version that is not SemVer, not newer than the newest release or written with the wrong `v` prefix, and a changelog whose section below Unreleased has no valid release heading. The link definitions at the end of the file are not updated.
- The `yank` command marks a release as withdrawn by adding `[YANKED]` after the date in its heading. It refuses a missing or already yanked release and a heading that is not a valid release heading.
- The `search` command finds the entries of all sections that match some words, best first, as `<section> <kind> <number>: <text>`. It ignores case, stop words and word endings, matches a word of 4 or more letters that no entry has by its nearest spelling, within one or two typos, and ranks rarer words higher; `--kind` and `--limit` narrow the result.
- `install` and `doctor` teach a coding agent to keep the changelog with this tool: `install claude` installs or updates the Claude Code plugin `changelog` of the marketplace `opinionated`, this repository, for the project in the current directory. The plugin's skill holds the instructions and lets the agent run `changelog` without asking for permission while it uses the skill. `doctor` checks the changelog, the `PATH` and the plugin with its version.
- `install.sh` installs a release binary on Linux and macOS without Go. It picks the newest release, or the version in `CHANGELOG_VERSION`, verifies the archive against the release's `sha256sums.txt` and installs `changelog` into `CHANGELOG_INSTALL_DIR` (default `~/.local/bin`).
- Releases attach binaries for Linux, macOS and Windows, with the licenses of what they contain and a `sha256sums.txt`.
