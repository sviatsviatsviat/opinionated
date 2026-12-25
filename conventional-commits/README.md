# conventional-commits

A small CLI that checks a commit message against the Conventional Commits format, for coding agents and the `commit-msg` hook of a project: the Go module `github.com/sviatsviatsviat/opinionated/conventional-commits`, released under the tags `conventional-commits/vX.Y.Z`.

Agents write a commit subject wrong in small ways: no type, a type nobody uses, a scope the project does not have, a trailing period. `conventional-commits check` tells what is wrong.

## Install

On Linux or macOS, without Go. The script downloads the newest release for your machine, checks it against the release's `sha256sums.txt` and puts `conventional-commits` in `~/.local/bin`:

```sh
curl -fsSL https://raw.githubusercontent.com/sviatsviatsviat/opinionated/main/conventional-commits/install.sh | sh
```

Set `CONVENTIONAL_COMMITS_VERSION` (such as `v0.1.0`) to pick a release and `CONVENTIONAL_COMMITS_INSTALL_DIR` to pick the directory. On Windows, or to install by hand, download the archive and `sha256sums.txt` from the `conventional-commits/vX.Y.Z` release on the [releases page](https://github.com/sviatsviatsviat/opinionated/releases), verify the checksum and put `conventional-commits` or `conventional-commits.exe` on your `PATH`.

With Go, install from source instead:

```sh
go install github.com/sviatsviatsviat/opinionated/conventional-commits@latest
```

## Commands

`check` reads one commit message from stdin and prints each problem of its subject on stdout, one per line, then exits 1. It prints nothing and exits 0 when there is none. Any error, invalid usage included, prints `conventional-commits: error: ...` to stderr and exits 1.

The subject is the first line that is neither blank nor starts with `#`, without trailing whitespace; the rest of the message is not read. It must be `<type>: <subject>` or `<type>(<scope>): <subject>`, with `!` before the colon for a breaking change. The type is one of `feat`, `fix`, `refactor`, `test`, `docs` and `chore`, and the subject does not end with a period. A subject that does not have the form is reported alone, since the other parts are unknown.

```console
$ printf 'feature(web): add a page.\n' | conventional-commits check --scopes=hook,ci
commit message: type must be "feat", "fix", "refactor", "test", "docs" or "chore", not "feature"
commit message: scope must be "hook" or "ci", not "web"
commit message: subject must not end with a period
```

`--scopes=a,b` limits the scopes a commit may name; the flag may be repeated. A subject without a scope always passes, and without the flag any scope passes. An empty list or an empty name, as in `--scopes=` or `--scopes=a,,b`, is a usage error, since it would silently allow every scope.

A subject that git writes itself passes: one that starts with `fixup! `, `squash! `, `amend! `, `Revert "` or `Reapply "`, or a merge that names a quoted ref, such as `Merge branch 'topic'`, `Merge remote-tracking branch 'origin/main'`, `Merge tag 'v1'` or `Merge commit 'abc'`, and their plurals for a merge of several. The quote is part of the match, so `Merge the two parsers` is refused.

`version` prints the version as `vX.Y.Z`; a binary built between releases prints the last one. `help [<command>]` prints what `<command> --help` does, or an overview of all commands.

## Use as a hook

git passes the `commit-msg` hook the path of the message in `$1`, so a project's hook is one line, with its own scopes:

```sh
#!/bin/sh
exec conventional-commits check --scopes=ci,deps,agents <"$1"
```

Commit it, for example as `.githooks/commit-msg` with the executable bit, and run `git config core.hooksPath .githooks` once in each clone. To check a commit already made: `git log -1 --format=%B | conventional-commits check`.

## Use with Claude Code

The plugin `conventional-commits` of the marketplace `opinionated`, which is this repository, has the skill that tells a coding agent the format, the types, how to word a subject and a body, and when to add a `BREAKING CHANGE:` footer. Add it to a project with two commands, run in the project:

```sh
claude plugin marketplace add sviatsviatsviat/opinionated@marketplace/v3 --scope=project
claude plugin install conventional-commits@opinionated --scope=project
```

Everyone who works on the project runs both commands once, as the pin in `.claude/settings.json` neither adds the marketplace to a machine nor installs the plugin. If the project already pins `marketplace/v3` or a newer one, for example for `changelog` or `adr`, write its own pin in the first command, which otherwise replaces it, an older pin as well as a newer one. Commit that file and restart Claude Code to load the plugin. After an update of the tool, run the first command with the new marketplace version, then `claude plugin update conventional-commits@opinionated --scope=project`, and commit the settings; `plugin install` alone does not update. A project that has `changelog` updates it to 0.4.0 or later first: 0.3.0 and earlier overwrite the pin with a marketplace without this plugin. The skill runs no command, so it needs no permission for the tool: the `commit-msg` hook runs the check.

## Development

Run these from the repository root:

- `./conventional-commits/scripts/check.sh` is the full check: tests, those of `install.sh` included, vet, lint with the `gopinionated-lint` plugins, `deadcode`, `deadexport`, `cohesion` and `jscpd`, and `changelog check` on the changelog. It prints nothing on success, except the `commentchurn` warnings, which do not fail it. It needs `origin/main`.
- `./conventional-commits/scripts/doctor.sh` tells whether the tools the check and the contribution workflow need are installed; it installs none.
- `./conventional-commits/scripts/build.sh` builds `conventional-commits/conventional-commits`, the binary, to try it by hand.

`plugin/` is the Claude Code plugin `conventional-commits` of the marketplace `opinionated`. Its version in `plugin/.claude-plugin/plugin.json` is that of the tool, which `conventional-commits version` prints: raise it in the pull request of a release, as Claude Code updates the plugin only when it changes. A release whose tag is not `conventional-commits/v` and this version is refused, as is one whose marketplace entry, `metadata.version` or `requiredMarketplace` disagree, or whose `marketplace/vN` is on another commit; [the root README](../README.md#releasing-a-tool-with-a-plugin) has the steps. The same commit adds the entry `conventional-commits` to `../.claude-plugin/marketplace.json` at that tag, and `requiredMarketplace` in `main.go` is the first marketplace version that lists this release. A test checks that, once the marketplace lists `conventional-commits`, it is not older than that and the entry is at the tag of the plugin's version.

## Changelog

[CHANGELOG](CHANGELOG.md)

## License

[Apache 2.0](../LICENSE). The binary includes [Kong](https://github.com/alecthomas/kong), which parses the command line, under the MIT License.
