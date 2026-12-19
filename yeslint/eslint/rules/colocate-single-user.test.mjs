import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./colocate-single-user.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

// The rule reads the whole program, so the files exist on disk.
const files = {
  "shared.ts": `export type Used = string;
export const OWN = 1;
export const doubled = OWN * 2;
export const SOLO = 1;
export const twice = SOLO * 2;
export interface Both { id: string }
export interface Nobody { id: string }
export class Alone {}
export function isAlone(value: Alone): boolean { return value !== null; }
`,
  "apart.ts": `export type Outcome = "valid" | "corrupt";
export interface Options { limit: number }
export const LIMIT = 8;
const shorthand = 1;
export { shorthand };
`,
  "index.ts": `export type { Options } from "./apart.js";
`,
  "first.ts": `import { Alone, isAlone, OWN, doubled } from "./shared.js";
import type { Both, Used } from "./shared.js";
import type { Outcome } from "./apart.js";
import { LIMIT, shorthand } from "./apart.js";
import type { Options } from "./index.js";
export const first = (both: Both, used: Used, outcome: Outcome, options: Options) =>
  [isAlone(new Alone()), OWN, doubled, both, used, outcome, options, LIMIT, { shorthand }];
`,
  "second.ts": `import type { Both, Used } from "./shared.js";
import { OWN, doubled } from "./shared.js";
export const second = (both: Both, used: Used) => [both, used, OWN, doubled];
`,
  "apart.test.ts": `import type { Outcome } from "./apart.js";
export const expected: Outcome = "valid";
`,
};

const root = mkdtempSync(join(tmpdir(), "single-user-"));
for (const [name, text] of Object.entries(files)) writeFileSync(join(root, name), text);
writeFileSync(
  join(root, "tsconfig.json"),
  JSON.stringify({ compilerOptions: { module: "nodenext", strict: true }, include: ["*.ts"] }),
);
afterAll(() => rmSync(root, { recursive: true, force: true }));

const tester = new RuleTester({
  languageOptions: {
    parser: tseslint.parser,
    parserOptions: { project: "./tsconfig.json", tsconfigRootDir: root },
  },
});
const fixture = (name) => ({ filename: join(root, name), code: files[name] });
const apart = (name) => ({ messageId: "apart", data: { name, user: "first.ts" } });

tester.run("colocate-single-user", rule, {
  valid: [
    {
      name: "used only by its own file, by two files or by none; classes and functions",
      ...fixture("shared.ts"),
    },
    { name: "a re-export declares nothing", ...fixture("index.ts") },
  ],
  invalid: [
    {
      name: "types and consts with one user, through an index, a shorthand and despite a test",
      ...fixture("apart.ts"),
      errors: [apart("Outcome"), apart("Options"), apart("LIMIT"), apart("shorthand")],
    },
  ],
});
