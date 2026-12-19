# node-quality-checks

`node-check-pins.mjs` enforces package policies for Node projects that use pnpm. Download the script from a [GitHub release](https://github.com/sviatsviatsviat/opinionated/releases) tagged `node-quality-checks/vX.Y.Z` and run it with Node from the directory containing the project's `package.json`.

```sh
node path/to/node-check-pins.mjs
```

The check requires an exact `pnpm@N.N.N` in `packageManager`, `saveExact: true` in `pnpm-workspace.yaml`, and a `.node-version` file. It reports runtime dependencies in `package.json`. A project with a TypeScript dev dependency or peer, or a Node types dev dependency, must pin `@types/node` to a numeric version with the same major as `.node-version`. The numeric majors of the `eslint` and `@eslint/js` dev dependency pins must agree. GitHub tags have no numeric major for this comparison. The check exits 1 on findings or input errors and 0 on success.

Run `wat check versions.node` in the same project to validate the dependency and Node version pins and the `@types/node` major. [yeslint](../yeslint/README.md) runs both checks.

## Development

From the repository root, run `bash .github/scripts/install-wat.sh` and put the pinned Wat binary on your `PATH`. From `node-quality-checks/`, run `./scripts/doctor.sh` to see the tools, `./scripts/check.sh` to check the project, and `./scripts/build.sh` to stage the script in `dist/`.

Releases use `node-quality-checks/vX.Y.Z` tags on `main`. The tag version must match `package.json` and a nonempty `[vX.Y.Z]` section in [CHANGELOG.md](CHANGELOG.md). The release attaches `node-check-pins.mjs`.
