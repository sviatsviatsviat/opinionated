#!/usr/bin/env node
// Enforces Node package policies alongside Wat's version checks.
import { readFile } from "node:fs/promises";
import process from "node:process";

const manifestFile = "package.json";
const workspaceFile = "pnpm-workspace.yaml";
const nodeVersionFile = ".node-version";
const pnpmVersion = /^pnpm@\d+\.\d+\.\d+$/;
const saveExact = /^saveExact: true$/m;

/** The major version of an npm dependency with a numeric version pin. */
const major = (version) => /^(\d+)\./.exec(version ?? "")?.[1];

try {
  const [manifest, workspace, nodeVersion] = await Promise.all([
    readFile(manifestFile, "utf8"),
    readFile(workspaceFile, "utf8"),
    // Require the Node pin even when the project has no @types/node dependency.
    readFile(nodeVersionFile, "utf8"),
  ]);
  const pkg = JSON.parse(manifest);
  const problems = [];
  if (Object.keys(pkg.dependencies ?? {}).length > 0) {
    problems.push(`${manifestFile}: runtime dependencies at the root need an ADR first`);
  }
  if (!pnpmVersion.test(pkg.packageManager ?? "")) {
    problems.push(`${manifestFile}: packageManager ${pkg.packageManager} must be pnpm@N.N.N`);
  }
  if (!saveExact.test(workspace)) {
    problems.push(`${workspaceFile}: must set saveExact: true`);
  }
  const nodeTypes = pkg.devDependencies?.["@types/node"];
  const typescript = pkg.devDependencies?.typescript ?? pkg.peerDependencies?.typescript;
  const node = nodeVersion.trim();
  if ((nodeTypes !== undefined || typescript !== undefined) && major(nodeTypes) !== major(node)) {
    problems.push(`${manifestFile}: @types/node ${nodeTypes} must match Node ${node}`);
  }
  const eslint = pkg.devDependencies?.eslint;
  const eslintJs = pkg.devDependencies?.["@eslint/js"];
  if (major(eslint) !== major(eslintJs)) {
    problems.push(`${manifestFile}: eslint ${eslint} and @eslint/js ${eslintJs} must share a major`);
  }
  if (problems.length > 0) {
    console.error(problems.join("\n"));
    process.exitCode = 1;
  }
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}
