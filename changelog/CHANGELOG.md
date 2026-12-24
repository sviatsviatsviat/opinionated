# Changelog

All notable user-visible changes to changelog are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project intends to use [Semantic Versioning](https://semver.org/). Releases are tagged `changelog/vX.Y.Z` and their headings read `## [vX.Y.Z] - YYYY-MM-DD`.

## [Unreleased]

### Added

- The `show` command prints the body of a section, Unreleased by default, with its entries numbered 1., 2., ... in every kind so that one can be named by number, or as written with `--raw` for release notes.
- The `check` command reports where a changelog does not follow Keep a Changelog: the sections, their headings, versions, dates, order and entries, and the kinds of change. `--package-json` also compares the newest release with the version of a `package.json`, and `--git-tags` requires a release section for every tag of a prefix. It exits 1 on findings.
