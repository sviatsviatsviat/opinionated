---
name: changelog
description: Maintain CHANGELOG.md with the changelog tool. Use when a change alters what a user of the project can observe, when editing the Unreleased section, or when the user asks to release or withdraw a version.
allowed-tools: Bash(changelog *)
---

# Changelog

CHANGELOG.md follows Keep a Changelog. Change entries and releases only with `changelog`, which keeps the format valid. The repository's own rules for the changelog win over this skill.

The commands use `CHANGELOG.md` in the current directory. For another one, such as a package's in a monorepo, put `--file` first: `changelog --file packages/api/CHANGELOG.md show`.

## What gets an entry

Anything a user of the project can observe, new or changed: a command, option, output, exit code, file format, configuration or security property. A change with no such effect (internal refactor, tests, CI, lint configuration, documentation only) leaves the changelog alone. Add the entry under Unreleased in the same change as the behavior.

## How to write it

- Write the outcome for the user, not the implementation; name no internal package or helper.
- One entry per change, with its related details, on one line without a list marker. A change that asks the user to do several things, such as the steps of a migration, is several changes for this rule: give each step or each separate thing to do its own entry, and keep in an entry only the details of that one change. An entry of more than 400 characters is a sign that it holds more than one.
- A breaking change starts with `**Breaking:**` and says what the user must change.
- Kinds: added, changed, deprecated, removed, fixed, security. Use changed, removed and fixed only for behavior an earlier release shipped; behavior new since the last release stays added, however often it changed.

## Commands

First look for an entry to extend instead of adding a second one:

    changelog show                 # Unreleased, entries numbered 1., 2., ... in each kind
    changelog show --kind=added    # only one kind
    changelog show --kind=added --entry=2 --raw   # one entry's text, without its marker
    changelog search dead links    # Unreleased and all releases; matches words and typos, not meaning
    changelog show v1.2.0 --raw    # another release, as written

Then change Unreleased. `-` reads the entry from stdin, which avoids shell quoting and lets an entry start with a dash. `add` refuses an entry that is already under that kind of Unreleased and names the existing one, so do not repeat a command: extend that entry with `edit`.

    changelog add fixed - <<'ENTRY'
    `check` no longer fails on a file without a final newline.
    ENTRY
    changelog edit added 2 --expect 'search' - <<'ENTRY'
    The `search` command also finds entries by typo.
    ENTRY
    changelog edit added 2 --expect 'old words' --replace 'old words' --with 'new words'
    changelog remove added 2 --expect 'The `search` command'

To revise an entry, prefer `--replace ... --with ...` to sending all of it again: the old text must occur exactly once in the entry, as `show --raw` prints it, or nothing changes and the error says how often it was found. An empty `--with` deletes the text. `-` for `--replace`, `--with` or the entry reads it from stdin, for text with backticks; only one of them can. Send the whole entry only when most of it changes, starting from `show --kind=<kind> --entry=<n> --raw`, which prints the text `edit` takes on stdin; an entry with continuation lines or nested content shows them too, and `edit` takes one line only.

`add` and `edit` print the entry as it is now, as `added 3: The search command also…`, and `remove` the one that is gone, as `removed added 3: …`, each cut to one line: the number in it is the one for the next `edit` or `remove`, so `show` is not needed to find it. Use `show --entry` for the whole text.

When `add` or `edit` leaves an entry of more than 400 characters, it prints a warning to stderr and still succeeds with the entry written. Split it: `edit` the entry down to its first change and `add` the others, each its own entry.

Entry numbers are the ones `show` prints and shift after `remove`, so a stale number names another entry. Therefore every `remove` and `edit` requires `--expect <text>`, text the entry must contain, as `show --raw` prints it: without it, or if the entry lacks it, nothing changes and the error shows the entry the number names now. Run `show` again after a `remove`. Then run `changelog check`; it prints nothing when the file is right. Fix a problem it reports by editing the file by hand, then run it again. For an npm package run `changelog check npm` instead: it also reports a version in `package.json` that is not the newest release, which you fix in `package.json`. `changelog init` creates a changelog that does not exist yet.

## Releasing

Only when the user asks. `changelog release v1.3.0` turns Unreleased into that release dated today, written with the `v` prefix the earlier releases use. It leaves the link definitions at the end of the file alone, so update them by hand. Tagging and publishing are the user's.

When the user asks to withdraw a release, `changelog yank v1.2.0` marks it `[YANKED]`; its entries stay.

`changelog help add` explains a command, `changelog version` prints the version and `changelog doctor` checks the setup.
