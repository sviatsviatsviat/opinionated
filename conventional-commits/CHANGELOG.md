# Changelog

All notable user-visible changes to conventional-commits are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project intends to use [Semantic Versioning](https://semver.org/). Releases are tagged `conventional-commits/vX.Y.Z` and their headings read `## [vX.Y.Z] - YYYY-MM-DD`.

## [Unreleased]

## [v0.1.0] - 2026-12-25

### Added

- `conventional-commits check` reads one commit message from stdin and prints each problem of its subject on stdout, one per line, then exits 1; it prints nothing and exits 0 when there is none. The subject is the first line that is neither blank nor starts with `#`, and it must be `<type>: <subject>` or `<type>(<scope>): <subject>`, with `!` before the colon for a breaking change.
- `check` accepts the types `feat`, `fix`, `refactor`, `test`, `docs` and `chore`, and refuses a subject that ends with a period. A subject that does not have the form is reported alone.
- `check --scopes=a,b` limits the scopes a commit may name; the flag may be repeated, and a subject without a scope always passes. Without the flag any scope passes. An empty list or an empty name, as in `--scopes=` or `--scopes=a,,b`, is a usage error, since it would silently allow every scope.
- `check` accepts a subject that git writes itself: one that starts with `fixup! `, `squash! `, `amend! `, `Revert "` or `Reapply "`, or a merge that names a quoted ref, such as `Merge branch 'topic'` or `Merge tags 'a' and 'b'`. `Merge the two parsers` is still refused.
- `conventional-commits version` prints the version and `conventional-commits help [<command>]` explains a command. Any error prints `conventional-commits: error: ...` to stderr and exits 1.
- `install.sh` installs the newest release of `conventional-commits` for Linux or macOS without Go, after it checks the archive against the release's `sha256sums.txt`. `CONVENTIONAL_COMMITS_VERSION` picks a release and `CONVENTIONAL_COMMITS_INSTALL_DIR` the directory.
- The Claude Code plugin has the skill `conventional-commits`, which tells an agent the format, the types, how to word a subject and a body, and when to add a `BREAKING CHANGE:` footer.
- `conventional-commits help` shows the two `claude plugin` commands that add the Claude Code plugin to a project, and the README says the same under "Use with Claude Code". The marketplace `opinionated` lists the plugin at the tag `conventional-commits/v0.1.0`.
- Releases attach binaries for Linux, macOS and Windows, with the licenses of what they contain and a `sha256sums.txt`.
- A project that has `changelog` updates it to 0.4.0 or later before it adds this plugin: 0.3.0 and earlier move the pin of the marketplace back to their own release when they install their plugin, and that marketplace does not have `conventional-commits`.
