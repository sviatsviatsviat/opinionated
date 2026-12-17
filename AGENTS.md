# Repository instructions

opinionated is a monorepo of opinionated linters, static analyzers and coding standards for Go, TypeScript and C#. Its users are the projects that run these tools in their editors, hooks and CI.

## Layout

- Each top-level folder is a self-contained project with its own README, CHANGELOG, scripts, CI and releases, tagged `<folder>/v<version>`. The user tags releases.
- The root holds only what all of them share.

## Commands

- `wat check` runs the repository checks configured in [.wat.json](.wat.json). Run it after the final change.
- A project's checks are its own `scripts/check.sh`, with `scripts/doctor.sh` for the tools it needs and `scripts/build.sh` to try it by hand; [gopinionated-lint](gopinionated-lint/README.md#development). Run the check of each project you changed after the final change.

## Starting a change

- One branch per change, `<type>/<slug>`, from `main` updated from `origin` (`git pull --ff-only`). When the change is done, push the branch and open a pull request against `main`. The user reviews and merges; never merge a pull request or push to `main`.
- Inspect the execution path you change, its callers and its tests. For a bug, reproduce it, or state what prevents reproduction.
- Stop and ask when the request is ambiguous about anything a user can see: a rule, its message, a CLI flag, output or exit code, or a config a project writes.

## Writing the change

- **Scope:** implement the requested behavior and the supporting changes it needs. No drive-by refactors, renames or reformatting.
- **Simplicity:** the simplest implementation that satisfies the current requirements. A new abstraction or option needs a concrete responsibility, or two real call sites today. Remove what your change made dead.
- **Failures:** never hide a failure behind a successful-looking default.
- **Checks:** never suppress, skip or loosen a check to get green. If you think a check is wrong, stop and ask, quoting the exact error.
- **Exemptions need the user's consent.** Never add or widen an exemption (an inline suppression, an excluded path, a disabled rule, a skipped test, a loosened threshold) without the user saying yes to that specific exemption. Listing an exception in a proposal is not consent.

## Finishing

- **Tests:** behavior tests for the changed behavior and for credible regression risks. For a bug fix, show that the regression test fails without the fix. Fixtures are small and synthetic.
- **Docs:** update comments, the language's README and CHANGELOG together with what they describe. Add no new Markdown files unless the user asks. Markdown is not hard-wrapped: each paragraph and list item is one line.
- **Commits:** conventional commits, as the [conventional-commits skill](.agents/skills/conventional-commits/SKILL.md) says.
- **Done means** the checks pass after the last edit, the request is met, the complete diff (including new files) is inspected and limited to it.
- **Report** the behavior changed, the verification performed with results, and what was not checked.
