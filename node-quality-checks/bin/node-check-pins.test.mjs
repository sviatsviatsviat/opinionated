import assert from "node:assert/strict";
import { execFile } from "node:child_process";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import process from "node:process";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";

const bin = fileURLToPath(new URL("./node-check-pins.mjs", import.meta.url));
const run = promisify(execFile);
const manifest = {
  packageManager: "pnpm@12.23.0",
  peerDependencies: { eslint: "^10.0.0", typescript: "^6.0.3" },
  devDependencies: { eslint: "10.17.0", "@eslint/js": "10.0.1", "@types/node": "26.6.12" },
};

async function fixture(t, pkg, workspace, nodeVersion) {
  const cwd = await mkdtemp(join(tmpdir(), "node-check-pins-"));
  t.after(() => rm(cwd, { force: true, recursive: true }));
  await writeFile(join(cwd, "package.json"), JSON.stringify(pkg));
  await writeFile(join(cwd, "pnpm-workspace.yaml"), workspace);
  if (nodeVersion !== undefined) {
    await writeFile(join(cwd, ".node-version"), nodeVersion);
  }
  return () => run(process.execPath, [bin], { cwd });
}

test("accepts exact pnpm, peer ranges and matching ESLint majors", async (t) => {
  const check = await fixture(t, manifest, "saveExact: true\n", "26.13.1\n");
  assert.deepEqual(await check(), { stdout: "", stderr: "" });
});

test("reports every unapproved package policy violation", async (t) => {
  const check = await fixture(
    t,
    {
      ...manifest,
      packageManager: "npm@12.23.0",
      dependencies: { helper: "1.0.0" },
      devDependencies: { ...manifest.devDependencies, "@eslint/js": "9.0.0" },
    },
    "saveExact: false\n",
    "26.13.1\n",
  );
  await assert.rejects(check, (error) => {
    assert.equal(error.code, 1);
    assert.equal(error.stdout, "");
    assert.deepEqual(error.stderr.trim().split("\n"), [
      "package.json: runtime dependencies at the root need an ADR first",
      "package.json: packageManager npm@12.23.0 must be pnpm@N.N.N",
      "pnpm-workspace.yaml: must set saveExact: true",
      "package.json: eslint 10.17.0 and @eslint/js 9.0.0 must share a major",
    ]);
    return true;
  });
});

test("requires a Node version file even without a Node types pin", async (t) => {
  const check = await fixture(t, { packageManager: manifest.packageManager }, "saveExact: true\n");
  await assert.rejects(check, (error) => {
    assert.equal(error.code, 1);
    assert.match(error.stderr, /ENOENT.*\.node-version/);
    return true;
  });
});

test("requires a Node types pin for a TypeScript peer", async (t) => {
  const pkg = { ...manifest, devDependencies: {} };
  const check = await fixture(t, pkg, "saveExact: true\n", "26.13.1\n");
  await assert.rejects(check, (error) => {
    assert.equal(error.code, 1);
    assert.match(error.stderr, /@types\/node undefined must match Node 26\.13\.1/);
    return true;
  });
});

test("rejects a Node types GitHub tag in place of a numeric pin", async (t) => {
  const pkg = {
    ...manifest,
    devDependencies: { ...manifest.devDependencies, "@types/node": "github:owner/types#v26.6.12" },
  };
  const check = await fixture(t, pkg, "saveExact: true\n", "26.13.1\n");
  await assert.rejects(check, (error) => {
    assert.equal(error.code, 1);
    assert.match(error.stderr, /@types\/node github:owner\/types#v26\.6\.12 must match Node 26\.13\.1/);
    return true;
  });
});
