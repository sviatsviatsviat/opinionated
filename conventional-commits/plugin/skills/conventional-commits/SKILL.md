---
name: conventional-commits
description: Use when committing, or when writing or reviewing a commit message.
---

# Conventional commits

```text
<type>(<optional-scope>): <imperative subject>

<optional body explaining why>
```

- Types: `feat` (new behavior a user can observe), `fix`, `refactor` (no behavior change), `test`, `docs`, `chore` (build, CI, tooling, dependencies, agent instructions).
- Scope: the area touched; leave it out when the change spans several. The project's scopes are in its instructions or its `commit-msg` hook.
- Subject: imperative mood, concise, no trailing period, names the change rather than the files.
- Body: motivation, compatibility or a non-obvious tradeoff. Leave it out when the subject says it all.
- A change that breaks a released contract adds a `BREAKING CHANGE:` footer.
- A project's `commit-msg` hook can run `conventional-commits check`, which prints what is allowed when it refuses a message.

```text
feat(parser): accept a trailing comma
fix(cli): exit 1 on an unknown flag
chore(deps): bump the linter
```
