import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, relative } from "node:path";
import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./no-unused-export.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

// The rule reads the whole program, so the files exist on disk.
const files = {
  "types.ts": `export interface Nobody { id: string }
export type Own = string;
export const own: Own = "a";
export enum Mode { On }
export class Tested {}
export class Passed {}
export default class {}
`,
  "pass.ts": `export { Passed } from "./types.js";
`,
  "types.test.ts": `import { Tested } from "./types.js";
export const tested = new Tested();
`,
  "used.ts": `export interface Shape { id: string }
export class Built {}
export type Listed = number;
export function unused(): void {}
export const spare = 1;
interface Hidden { id: string }
export const hidden: Hidden = { id: "a" };
`,
  "user.ts": `import * as used from "./used.js";
import type { Listed } from "./used.js";
export const user = (shape: used.Shape, listed: Listed) => [new used.Built(), shape, listed];
`,
  "api.ts": `export interface Published { id: string }
export class Helper {}
`,
  "entry.ts": `export * from "./api.js";
export type Declared = string;
`,
  "classes.mjs": `export class Imported {}
export class OnlyTested {}
export class Unimported {}
export const spare = 1;
`,
  "importer.mjs": `import { Imported } from "./classes.mjs";
export const imported = new Imported();
`,
  "classes.test.mjs": `import { OnlyTested } from "./classes.mjs";
export const tested = new OnlyTested();
`,
};

const root = mkdtempSync(join(tmpdir(), "unused-export-"));
// Relative to the working directory, as a project writes it.
const entries = [relative(process.cwd(), join(root, "entry.ts"))];
for (const [name, text] of Object.entries(files)) writeFileSync(join(root, name), text);
writeFileSync(
  join(root, "tsconfig.json"),
  JSON.stringify({
    compilerOptions: { module: "nodenext", strict: true, allowJs: true },
    include: ["*.ts", "*.mjs"],
  }),
);
afterAll(() => rmSync(root, { recursive: true, force: true }));

const tester = new RuleTester({
  languageOptions: {
    parser: tseslint.parser,
    parserOptions: { project: "./tsconfig.json", tsconfigRootDir: root },
  },
});
const fixture = (name) => ({ filename: join(root, name), code: files[name] });
const unused = (name) => ({ messageId: "unused", data: { name } });

tester.run("no-unused-export", rule, {
  valid: [
    {
      name: "types another file uses; functions, consts and types that are not exported",
      ...fixture("used.ts"),
    },
    {
      name: "types an entry re-exports are public",
      ...fixture("api.ts"),
      options: [{ entries }],
    },
    { name: "types an entry declares are public", ...fixture("entry.ts"), options: [{ entries }] },
  ],
  invalid: [
    {
      name: "unused, used only in its own file, only by a test, or only passed through",
      ...fixture("types.ts"),
      errors: ["Nobody", "Own", "Mode", "Tested", "Passed", "default"].map(unused),
    },
    {
      name: "without entries nothing is public",
      ...fixture("api.ts"),
      errors: [unused("Published"), unused("Helper")],
    },
    {
      name: "JavaScript classes, with a use by a test not counted",
      ...fixture("classes.mjs"),
      errors: [unused("OnlyTested"), unused("Unimported")],
    },
  ],
});
