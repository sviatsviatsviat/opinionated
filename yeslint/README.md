# yeslint

yeslint is an ESLint plugin for JavaScript and TypeScript. It provides ten rules under `quality/` and a recommended flat config.

## Install

Use Node.js 26 or newer, ESLint 10 and TypeScript 6. Releases are published to GitHub Packages. Map the scope in your project's `.npmrc` and authenticate with a token that has `read:packages` in your user-level npm configuration. [GitHub Packages authentication](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-npm-registry#authenticating-to-github-packages)

```ini
@sviatsviatsviat:registry=https://npm.pkg.github.com
```

```sh
pnpm add -D @sviatsviatsviat/eslint-plugin-yeslint eslint@^10.15.0 typescript@^6.0.3
```

In `eslint.config.mjs`, spread the recommended config and add the settings specific to your project. Give ESLint your `tsconfig` for the TypeScript files. The recommended config lints JavaScript without type information.

```js
import { defineConfig } from "eslint/config";
import yeslint from "@sviatsviatsviat/eslint-plugin-yeslint";

export default defineConfig(
  { ignores: ["dist/", "coverage/"] },
  ...yeslint.configs.recommended,
  {
    files: ["**/*.{ts,tsx,mts,cts}"],
    languageOptions: {
      parserOptions: { project: ["./tsconfig.json"], tsconfigRootDir: import.meta.dirname },
    },
  },
);
```

The recommended config also enables ESLint's recommended rules, the strict and stylistic type-checked typescript-eslint presets, JSDoc requirements on TypeScript declarations, and checks for unused or undocumented ESLint disable directives.

## Rules

| Rule | Reports |
| --- | --- |
| [`quality/colocate-single-user`](eslint/rules/colocate-single-user.mjs) | Exported types or constants used by exactly one other file that could hold them. |
| [`quality/constant-case-literal`](eslint/rules/constant-case-literal.mjs) | Constant-case names assigned values that are computed at runtime. |
| [`quality/extract-function-groups`](eslint/rules/extract-function-groups.mjs) | Functions or classes and their private helpers that belong together in a dedicated file. |
| [`quality/import-through-index`](eslint/rules/import-through-index.mjs) | Imports that bypass another directory's index. |
| [`quality/index-only-reexport`](eslint/rules/index-only-reexport.mjs) | Re-exports outside an index or beyond the declarations its directory owns. |
| [`quality/module-order`](eslint/rules/module-order.mjs) | Top-level declarations out of order. |
| [`quality/no-duplicate-string`](eslint/rules/no-duplicate-string.mjs) | Repeated string values that belong in a constant. |
| [`quality/no-unknown-domain-value`](eslint/rules/no-unknown-domain-value.mjs) | Uses of `unknown` as a domain value. |
| [`quality/no-unused-export`](eslint/rules/no-unused-export.mjs) | Exported types and classes unused by other files. |
| [`quality/static-on-object`](eslint/rules/static-on-object.mjs) | Static methods that do work belonging to an object or dispatch over a union of classes. |

Set `entries` on `quality/no-unused-export` to preserve the public API of a library. Paths are relative to the project root.

```js
{
  files: ["**/*.{ts,tsx,mts,cts}"],
  rules: { "quality/no-unused-export": ["error", { entries: ["src/index.ts"] }] },
}
```

The recommended config runs this rule on TypeScript. For JavaScript, include the files in a `tsconfig` with `allowJs`, supply its `parserOptions` for those files and enable `quality/no-unused-export` on them.

`quality/import-through-index` recognizes the `#`, `@/` and `~/` aliases. To use different aliases, set `aliasPrefixes`, for example `["error", { aliasPrefixes: ["@app/"] }]`.

## Development

From the repository root, run `bash .github/scripts/install-wat.sh` and `bash .github/scripts/install-changelog.sh`, and put the pinned Wat and [changelog](../changelog/README.md) binaries on your `PATH`. From `yeslint/`, run `./scripts/doctor.sh` to see the installed tools, `pnpm install --frozen-lockfile` to install dependencies, and `./scripts/build.sh` to pack the installable tarball in `dist/`.

`./scripts/check.sh` runs TypeScript, ESLint, Knip, jscpd, Prettier, and Vitest, then runs Wat's `versions.node` check and `changelog check npm` from `yeslint/`. It also runs the root `wat check` for the shared repository checks.

Releases use tags of the form `yeslint/vX.Y.Z` on `main`. The tag version must match `package.json` and a nonempty `[vX.Y.Z]` section in [CHANGELOG.md](CHANGELOG.md).
