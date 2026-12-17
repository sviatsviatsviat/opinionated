---
name: conventional-commits
description: Use when committing, or when writing or reviewing a commit message for opinionated.
---

# Conventional commits

```text
<type>(<optional-scope>): <imperative subject>

<optional body explaining why>
```

No hook checks the message yet, so keep to these:

- Types: `feat` (new behavior a user can observe), `fix`, `refactor` (no behavior change), `test`, `docs`, `chore` (build, CI, tooling, dependencies, agent instructions).
- Scope: the top-level folder touched, or a tooling area (`ci`, `deps`, `agents`); leave it out when the change spans several.
- Subject: imperative mood, concise, no trailing period, names the change rather than the files.
- Body: motivation, compatibility or a non-obvious tradeoff. Leave it out when the subject says it all.
- A change that breaks a released contract adds a `BREAKING CHANGE:` footer.

```text
feat(go): add file-size analyzer
fix(typescript): report imports that bypass index
chore(agents): add conventional-commits skill
```
