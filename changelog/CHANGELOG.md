# Changelog

All notable user-visible changes to changelog are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project intends to use [Semantic Versioning](https://semver.org/). Releases are tagged `changelog/vX.Y.Z` and their headings read `## [vX.Y.Z] - YYYY-MM-DD`.

## [Unreleased]

### Fixed

- `install claude` fails with exit 1, before it runs any `claude` command, when the source of the marketplace `opinionated` in `.claude/settings.json` starts with `-`, as `claude` could read it as an option. It added such a source as it was.

## [v0.4.0] - 2026-12-25

### Changed

- `install claude` pins the marketplace `opinionated` in `.claude/settings.json` to `marketplace/vN`, the marketplace version this `changelog` requires, where it pinned the tag of its own release `changelog/vX.Y.Z`. A pin to a newer marketplace version stays, as do pins to any other ref, such as a branch or a fork; an older pin, none and a pin to a `changelog/v*` tag move to the required one.
- `doctor` fails when the Claude Code plugin is older than `changelog`, not when it differs, and a newer plugin passes with the line `the Claude Code plugin is installed (X, newer than changelog Y, which can be updated)`; the failure no longer says to update `changelog` first.
- Before another tool with a plugin in this marketplace is added to a project, update `changelog` to this release: `changelog` 0.3.0 and earlier still move the pin of the marketplace to their own release when they install the plugin.
- `install claude` fails on a `.claude/settings.json` that is not JSON.
- The marketplace `opinionated` lists the plugin `changelog` at the tag of its own release instead of the state of the repository, so a marketplace tag made by the release of another tool still delivers the released plugin.

## [v0.3.0] - 2026-12-25

### Added

- `add` and `edit` print a warning to stderr when the entry they leave is longer than 400 characters, advising to split it into entries that each say one change or one step the user must take, and still write it and exit 0. The limit is fixed. The skill says to give each step of a migration its own entry.
- Every entry has a hash that names it for `edit` and `remove`: five lowercase letters such as `kbtqs`, calculated from the kind and the text of the entry whenever it is needed and never written to the changelog. It is the same on every platform and in every version, and equal for texts that `add` calls a repeat, as line breaks and runs of spaces do not count.
- `edit <hash> --replace <old> --with <new>` replaces a part of an Unreleased entry instead of all of it. The old text must occur exactly once in the entry, as written in the file, otherwise nothing changes and the error says how often it was found; an empty `--with` deletes it. `-` reads the entry, `--replace` or `--with` from stdin, for text with backticks, but only one of them.
- `show --entry=<hash>` prints one entry of a section, as `<hash>: <text>`, or with `--raw` its text without the list marker, which `edit` reads from stdin as it is when the entry is one line. The hash names the kind, so `--kind` with `--entry` is an error, and a hash that no entry of the section has is too. Continuation lines and nested content come as written.

### Changed

- **Breaking:** `edit` and `remove` take the hash of the entry instead of its kind and number, as `edit <hash> <entry>` and `remove <hash>`. Take the hash from `show`, `search`, `add` or `edit`. A number, an unknown hash, the hash of a release entry and a hash that two entries have are errors that change nothing, so a script that passes `added 2` must pass a hash, and the error says so.
- **Breaking:** `show` marks each entry with its hash and a colon, as `kbtqs:`, where it numbered them `1.`, and `search` prints `<section> <kind> <hash>: <text>` where it printed the number. A script that reads these numbers must read hashes.
- **Breaking:** `add`, `edit` and `remove` print the entry on stdout, as `added kbtqs: <text>`, `edited kbtqs -> added xmwpa: <text>` and `removed added xmwpa: <text>`, on one line cut to 72 characters with `…`. An edit changes the hash, so `edit` shows the new one. These commands printed nothing before: a script that expects empty output must change.
- **Breaking:** `check` reports an entry under Unreleased that repeats an earlier entry of its kind, as `entry kbtqs under Added has the hash of an earlier entry, ...`, so a file with such a repeat now fails. Neither entry can be named by `edit` and `remove`: remove the repeat by hand. Releases are not checked.
- **Breaking:** the plugin's skill of v0.2.1 teaches `edit added 2`, which `changelog` now rejects, so in each project that has the plugin run `changelog install claude` to install the skill of this version, which teaches hashes. `doctor` reports the older plugin and names this command.

### Fixed

- `edit` and `remove` no longer change or remove another entry than the one meant. A number that had shifted after an earlier `remove` named the next entry and the command exited 0. A hash names the content, so the one taken before the removal still names its entry, and the hash of a removed or edited entry names nothing and changes nothing.
- `add` refuses an entry whose text is already under the same kind of Unreleased, exits 1, changes nothing and names the existing one, as `the entry is already there as added kbtqs: First entry.`. `add` used to add it again. The same text under another kind or in a release is still accepted.
- `edit` refuses a result that has the text of another entry of its kind under Unreleased, which would leave both without a name of their own: it exits 1, changes nothing and names the hash they would share.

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
