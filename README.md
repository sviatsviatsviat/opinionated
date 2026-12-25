# opinionated

Opinionated linters, static analyzers and coding standards for Go, TypeScript and C#.

Each top-level folder is a self-contained project with its own README, changelog, CI and releases, tagged `<folder>/v<version>`.

- [adr](adr/README.md): a CLI that writes, reads and checks the architecture decision records of a project, for coding agents.
- [changelog](changelog/README.md): a CLI that reads, searches, checks and edits Keep a Changelog files, for coding agents.
- [conventional-commits](conventional-commits/README.md): a CLI that checks a commit message against the Conventional Commits format, for the `commit-msg` hook and coding agents.
- [gopinionated-lint](gopinionated-lint/README.md): Go linters, as golangci-lint plugins and standalone commands, and module-wide analyzers.
- [yeslint](yeslint/README.md): ESLint rules and a recommended flat config for JavaScript and TypeScript.

The repository is also `opinionated`, a [marketplace](.claude-plugin/marketplace.json) of Claude Code plugins for these tools.

## Releasing a tool with a plugin

A tool with a Claude Code plugin, such as `changelog`, is released by [release.yml](.github/workflows/release.yml), which a short workflow per tool starts on the tags `<tool>/v*`. The pull request of the release raises the version of the plugin in `<tool>/plugin/.claude-plugin/plugin.json`, points the entry of the tool in the marketplace at the tag `<tool>/vX.Y.Z`, raises `metadata.version` of the marketplace to N, which is a string, and sets `const requiredMarketplace = N` in `<tool>/main.go`; and its changelog has the section of the release. After it is merged, tag its commit on `main` with `<tool>/vX.Y.Z` and push the tag. That is all: the workflow checks that the tag is on `main`, that the four versions agree and that the tag `marketplace/vN` is free or already on this commit, builds the archives, and only then creates `marketplace/vN` on the same commit and publishes the GitHub release. Anything that disagrees stops it before anything is published. If a run fails after that, run it again, or only its failed jobs: a `marketplace/vN` on the commit of the release is kept and the release assets are replaced. A `marketplace/vN` on another commit stops the release; raise the version of the marketplace in a new pull request and tag again.

A tool adds itself by a caller like [changelog-release.yml](.github/workflows/changelog-release.yml) with its own name; `.github/scripts/verify-release.sh` is the check of the versions, tried by `.github/scripts/test-verify-release.sh`. The workflow relies on the Actions token being allowed to write contents and create tags, and on no tag rule that forbids creating `marketplace/*` tags by it.

## License

[Apache 2.0](LICENSE)
