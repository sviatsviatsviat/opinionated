# changelog

A small CLI to read, search, check and edit a [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) file by meaning, for coding agents: the Go module `github.com/sviatsviatsviat/opinionated/changelog`, released under the tags `changelog/vX.Y.Z`.

Agents get a changelog wrong in small ways: an entry under a released version, a second `### Added`, a heading that is not `## [X.Y.Z] - YYYY-MM-DD`. `changelog` reads the sections, kinds and entries as Markdown defines them, so headings in code fences and comments are not mistaken for structure, tells what is wrong and writes the edit from what it means, splicing bytes in so that the rest of the file stays as it was.

## Install

On Linux or macOS, without Go. The script downloads the newest release for your machine, checks it against the release's `sha256sums.txt` and puts `changelog` in `~/.local/bin`:

```sh
curl -fsSL https://raw.githubusercontent.com/sviatsviatsviat/opinionated/main/changelog/install.sh | sh
```

Set `CHANGELOG_VERSION` (such as `v0.1.0`) to pick a release and `CHANGELOG_INSTALL_DIR` to pick the directory. On Windows, or to install by hand, download the archive and `sha256sums.txt` from the `changelog/vX.Y.Z` release on the [releases page](https://github.com/sviatsviatsviat/opinionated/releases), verify the checksum and put `changelog` or `changelog.exe` on your `PATH`.

With Go, install from source instead:

```sh
go install github.com/sviatsviatsviat/opinionated/changelog@latest
```

## Commands

`--file` sets the changelog's path before any command; it defaults to `CHANGELOG.md` in the current directory. Any error, invalid usage included, prints `changelog: error: ...` to stderr and exits 1; invalid usage or an impossible edit leaves the file as it was. The commands that write print nothing on success.

`show [<version>]` prints the body of a section, Unreleased by default, without its heading and trailing link definitions. Each entry's list marker is replaced with its hash and a colon, such as `kbtqs:`, so that an entry can be named for `edit` and `remove`; nothing else changes. [Entry hashes](#entry-hashes) says what a hash is. `--raw` prints the body as written, for release notes. `--kind=<kind>` prints only the `###` heading of that kind and what is under it. `--entry=<hash>` prints only that entry, as `<hash>: <text>`, or with `--raw` its text alone, without the marker, so that an entry of one line goes to `edit` on stdin as it is; continuation lines and nested content come as written, and `edit` takes an entry of one line only. The hash names its kind, so `--kind` with `--entry` is an error; so is a hash that no entry of the section has, or that several do. Without `--entry`, an empty section or an absent kind prints nothing. An absent section is an error. The version ignores case and a leading `v`.

```sh
changelog show
changelog show --kind=added
changelog show --entry=kbtqs --raw
changelog show v0.1.0 --raw
```

`search <query>...` prints the entries of all sections that match the words, best first; bullets outside a `###` kind are not searched. The output is one block per match, `<section> <kind> <hash>: <text>`, where the hash is the one `show` prints and continuation lines follow as written. Matching ignores case, stop words and word endings, and rarer words rank higher. A query word that no entry has matches its nearest spellings instead, within one edit for words of 4 to 6 letters and two for 7 or more, where swapping neighbouring letters is one edit; a word with a digit always matches exactly. `--kind=<kind>` keeps one kind and `--limit=<n>` the best n, 10 by default. No match prints nothing and exits 0; a query without searchable words is an error.

```sh
changelog search dead links --kind=fixed
```

`check` prints each problem as `CHANGELOG.md:<line>: <problem>` and exits 1 when there is any; it prints nothing when the file is right. It reports:

- a first section that is not `## [Unreleased]`;
- a section heading that is not `## [X.Y.Z] - YYYY-MM-DD` with a SemVer version and a real date, followed by ` [YANKED]` when the release was withdrawn, or that does not use the `v` prefix the oldest release uses;
- a release without entries, or not older than the release above it;
- a `###` heading that is not one of Added, Changed, Deprecated, Removed, Fixed and Security, or that repeats in a section;
- an entry under Unreleased whose hash an earlier entry of Unreleased has, as `entry kbtqs under Added has the hash of an earlier entry, ...`: it repeats that entry, or, with a probability of about 1 in 2,400 for 100 entries, collides with it. Neither can then be named by `edit` and `remove`, so change one in the file by hand. Releases are not checked, so a published release never starts to fail.

`check npm` is for npm packages: it also reports when the version in the `package.json` next to the changelog is not that of the newest release, as `package.json: <problem>`. Before the first release there is nothing to compare.

`init` creates the changelog with a header and an empty `## [Unreleased]`; an existing file is an error.

`add <kind> <entry>` appends the entry as the last one of its kind under Unreleased, with the list marker of the kind's last entry. An entry whose text is already under that kind of Unreleased, ignoring line breaks and runs of spaces, is refused with exit 1 and nothing changed, as `the entry is already there as added 1: First entry.`, so a command that is run again does not leave it twice; the same text under another kind, or in a release, is fine. The kind is `added`, `changed`, `deprecated`, `removed`, `fixed` or `security`. A missing kind is created in this order, and a missing Unreleased before the first section. The entry is trimmed and must be one line that does not start with a list marker or consist only of `-` or `*`; `-` reads it from stdin, which avoids shell quoting of backticks and lets an entry begin with a dash; as an argument, such an entry needs `--` before it.

```sh
changelog add fixed - <<'ENTRY'
`check` no longer fails on a file without a final newline.
ENTRY
```

`add` prints the entry as it is now on stdout, as `<kind> <hash>: <text>`; `edit` prints `edited <old hash> -> <kind> <new hash>: <text>`, as an edit changes the hash; `remove` prints the one that is gone, as `removed <kind> <hash>: <text>`. The text is on one line and cut to 72 characters with `…`, and the hash is the one that `edit` and `remove` take next, so there is no need to run `show` to find it. A command that fails prints nothing on stdout. `show --entry` prints an entry in full.

```console
$ changelog add added "A check can report a warning beside its findings, and `wat check` prints it."
added uhlux: A check can report a warning beside its findings, and `wat check` prints…
$ changelog edit uhlux --replace "a warning" --with "warnings"
edited uhlux -> added pmsxs: A check can report warnings beside its findings, and `wat check` prints…
$ changelog remove pmsxs
removed added pmsxs: A check can report warnings beside its findings, and `wat check` prints…
```

An entry of more than 400 characters, runs of spaces counted once, is hard to read in release notes. `add` and `edit` write it and exit 0, but print a warning to stderr, after the line on stdout, advising to split it into entries that each say one change or one step the user must take, such as the steps of a breaking change. The limit is fixed.

```console
$ changelog add changed "$(printf 'word %.0s' $(seq 100))"
changed nqrsg: word word word word word word word word word word word word word word wo…
changelog: warning: changed nqrsg has 499 characters, more than 400: a long entry is hard to read in release notes, so consider splitting it into entries that each say one change or one step the user must take
```

`edit <hash> <entry>` replaces the text of the entry with that hash under Unreleased, its continuation lines and nested content included, and the marker stays. The hash comes from `show`, `search`, `add` or an earlier `edit`, and names the entry's content, so it does not shift when other entries are removed: it names the entry that was meant, or nothing, and then the file stays as it was. An edit changes the hash, so the old one names nothing afterwards and `edit` prints the new one. `edit <hash> --replace <old> --with <new>` replaces only a part: `<old>` must occur exactly once in the entry as written in the file, otherwise nothing changes and the error says how often it was found and shows the entry; an empty `--with` deletes it, and the result follows the rules of an entry. `-` reads the entry, `--replace` or `--with` from stdin, but only one of them, as stdin is one text; the line break that ends it is dropped. An edit that gives the entry the text of another entry is refused, naming the hash they would share, and changes nothing.

```sh
changelog edit kbtqs --replace 'old `text`' --with - <<'NEW'
new `text`
NEW
```

`remove <hash>` removes that entry, and the kind's heading with the last entry unless other content is under it. `edit` and `remove` work on Unreleased only; a hash of a release is an error that says where it is. A number, an unknown hash and a hash that two entries have are errors that change nothing. The v0.2.1 forms `edit added 2 <entry>` and `remove added 2` fail with an error that says entries are named by the hash `show` prints.

### Entry hashes

An entry is named by a hash of five lowercase letters, such as `kbtqs`. It is calculated from the entry every time and never written to the changelog or stored: the first 64 bits of the SHA-256 of the lowercase kind, a line break and the text, written as five letters, base 26. The text has its runs of whitespace, continuation lines included, as one space, the rule by which `add` refuses a repeat, so two entries have the same hash exactly when `add` would call one a repeat of the other. The kind is part of it, so the same text under `Added` and `Fixed` has two hashes, and `edit <hash>` needs no kind. The same entry has the same hash on every platform and in every later version.

There are 26^5 = 11,881,376 hashes. The probability that two of n entries share one is about n(n-1)/2 / 26^5: 1 in 9,700 for 50 entries, 1 in 2,400 for 100, 1 in 600 for 200. A hash that two entries have, because they repeat each other or collide, is an error for `show --entry`, `edit` and `remove`, which change nothing and give the lines of the entries; `check` reports it. Change one of them in the file by hand. A hash is written whole: a prefix, upper case or a number is not accepted. A hash can by chance spell a kind, such as `added` or `fixed`, about once in 6 million entries. No command takes a kind and a hash in the same place, so the first argument of `edit` and `remove` is read as a hash, and a kind followed by a number is taken for the old form only when no entry of Unreleased has that hash.

`release <version>` inserts `## [<version>] - <today>` under the Unreleased heading, so the entries become that release and an empty Unreleased stays above it. The version must be SemVer, written with the `v` prefix the oldest release has or lacks, and newer than the newest release. Unreleased must have entries, and the section below it a valid release heading. The link definitions at the end of the file are not updated.

```sh
changelog release v0.2.0
```

`yank <version>` marks a release as withdrawn: it adds ` [YANKED]` after the date in its heading and changes nothing else. The version ignores case and a leading `v`. A missing or already yanked release and a heading that is not a valid release heading are errors. Unpublishing the release is not done for you.

`install claude` installs the Claude Code plugin `changelog` for the project in the current directory, from the marketplace version it requires, or from a newer pin the project keeps, which can list a newer plugin, or moves an installed one to it; [Use with Claude Code](#use-with-claude-code) says what it does.

`doctor` prints one line per check, `ok` or `FAIL` with the fix, and exits 1 when any check fails: the changelog (`--file`) passes `check`, `changelog` is on the `PATH`, and the Claude Code plugin is installed for the current directory, enabled and not older than `changelog`. A newer plugin passes, and the line says that `changelog` can be updated.

`version` prints the version of `changelog` as `vX.Y.Z`; a binary built between releases prints the last one. `help [<command>]` prints what `<command> --help` does, or an overview of all commands.

## Use with Claude Code

In the directory where you start Claude Code, with `claude` on the `PATH`:

```sh
changelog install claude
changelog doctor
```

This adds the marketplace `opinionated`, which is this repository, and its plugin `changelog` to `.claude/settings.json`. The marketplace is pinned to the tag `marketplace/vN` with the version `N` that your `changelog` requires, and it lists each plugin at the tag of its own release. A pin that is newer than `N` stays, so that tools with plugins do not move each other's; so does a pin to any other ref, such as a branch, which is your choice; an older pin, none and a pin to a tag `changelog/vX.Y.Z`, as `changelog` 0.3.0 and earlier set, move to `N`. Commit that file. Everyone else who works on the project runs `changelog install claude` once too, as the settings alone do not install the plugin. Restart Claude Code to load it.

The plugin's skill holds the instructions the agent follows: what gets an entry, how to write it, and which commands to run. While it uses the skill, until your next message, Claude Code runs `changelog` commands without asking for permission, so it may ask for permission to use the skill instead.

Claude Code does not update the plugin by itself. Run `changelog install claude` again after an update of `changelog` and commit `.claude/settings.json`; `doctor` fails when the plugin is older than `changelog`, and says that `changelog` can be updated when the plugin is newer. Update `changelog` to 0.4.0 or later before you add another tool's plugin from this marketplace: `changelog` 0.3.0 and earlier overwrite the pin, so they would move it back.

## Development

Run these from the repository root:

- `./changelog/scripts/check.sh` is the full check: tests, those of `install.sh` included, vet, lint with the `gopinionated-lint` plugins, `deadcode`, `deadexport`, `cohesion` and `jscpd`. It prints nothing on success, except the `commentchurn` warnings, which do not fail it. It needs `origin/main`.
- `./changelog/scripts/doctor.sh` tells whether the tools the check and the contribution workflow need are installed; it installs none.
- `./changelog/scripts/build.sh` builds `changelog/changelog`, the binary, to try it by hand.

`plugin/` is the Claude Code plugin `changelog` of the marketplace `opinionated`. Its version in `plugin/.claude-plugin/plugin.json` is that of the tool: raise it in the pull request of a release, as Claude Code updates the plugin only when it changes. A release whose tag is not `changelog/v` and this version is refused, as is one whose marketplace entry, `metadata.version` or `requiredMarketplace` disagree, or whose `marketplace/vN` is on another commit; [the root README](../README.md#releasing-a-tool-with-a-plugin) has the steps. The same commit points the entry `changelog` in `../.claude-plugin/marketplace.json` at that tag. The marketplace has a whole-number version of its own in `metadata.version`, written as a string as Claude Code requires, which goes up with each release of a tool that has a plugin and is tagged `marketplace/vN`; `requiredMarketplace` in `main.go` is the first one that lists this release, so it is the number the release is tagged with, and a test checks that the marketplace is not older than it and that the entry is at the tag of the plugin's version.

## Changelog

[CHANGELOG](CHANGELOG.md)

## License

[Apache 2.0](../LICENSE). The binary includes these libraries, all under the MIT License; the release archives carry the license texts in `THIRD_PARTY_NOTICES`:

- [Kong](https://github.com/alecthomas/kong) parses the command line.
- [goldmark](https://github.com/yuin/goldmark) parses Markdown.
- [semver](https://github.com/Masterminds/semver) parses and compares versions.
- [snowball](https://github.com/kljensen/snowball) reduces words to their stems for `search`.
- [go-edlib](https://github.com/hbollon/go-edlib) measures how far a misspelled word is from another for `search`.
