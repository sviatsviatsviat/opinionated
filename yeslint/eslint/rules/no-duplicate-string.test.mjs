import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./no-duplicate-string.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

const typed = new RuleTester({
  languageOptions: {
    parser: tseslint.parser,
    parserOptions: {
      projectService: { allowDefaultProject: ["*.ts"] },
      tsconfigRootDir: import.meta.dirname,
    },
  },
});
const filename = "fixture.ts";

const duplicate = (text, line = 1) => ({
  messageId: "duplicate",
  data: { text: JSON.stringify(text), line },
});

typed.run("no-duplicate-string with types", rule, {
  valid: [
    {
      name: "a string written once",
      filename,
      code: `export const names = ["rate", "frames"];`,
    },
    {
      name: "assignments, returns, comparisons and cases of a literal union",
      filename,
      code: `type State = "idle" | "busy";
export class Job {
  private state: State = "idle";
  reset(): State { this.state = "idle"; return "idle"; }
  free(other: State | null): boolean { return this.state === "idle" || "idle" !== other; }
  label(): number { switch (this.state) { case "idle": return 0; case "busy": return 1; } }
}`,
    },
    {
      name: "discriminants and arguments of a literal union",
      filename,
      code: `type Result = { kind: "valid" } | { kind: "corrupt"; reason: number };
declare function log(level: "warn" | "error"): void;
export const results: Result[] = [{ kind: "corrupt", reason: 1 }, { kind: "corrupt", reason: 2 }];
log("warn"); log("warn");`,
    },
    {
      name: "the empty string",
      filename,
      code: `export const empty = ["", "", \`\`];`,
    },
    {
      name: "a declared member read by name",
      filename,
      code: `declare const block: { frames: number };
export const twice = block["frames"] + block["frames"];`,
    },
    {
      name: "keys the expected type declares, written or destructured",
      filename,
      code: `interface Row { "first-key": number }
type Either = { "first-key": number } | { other: number };
export const rows: Row[] = [{ "first-key": 1 }, { "first-key": 2 }];
export const either: Either = { "first-key": 3 };
export const record = { "a-b": 1 } satisfies Record<"a-b", number>;
export const more: Record<"a-b", number> = { "a-b": 2 };
export const read = ({ "first-key": value }: Row): number => value;`,
    },
    {
      name: "typeof results, member names, literal types and import paths",
      filename,
      code: `import type { A } from "./a.js";
import type { B } from "./a.js";
export interface Pair { "first-key": "same"; other: "same" }
export class Named { "first-key" = 1 }
export const check = (a: unknown, b: unknown): boolean => typeof a === "string" && typeof b === "string";`,
    },
  ],
  invalid: [
    {
      name: "a name repeated in a list and an untyped lookup",
      filename,
      code: `declare const fields: Record<string, unknown>;
export const order = ["frames"];
export const frames = fields["frames"];`,
      errors: [duplicate("frames", 2)],
    },
    {
      name: "keys no type declares",
      filename,
      code: `export const a = { "x-y": 1 };
export const b: Record<string, number> = { "x-y": 2 };
export const c = { ["x-y"]: 3 };`,
      errors: [duplicate("x-y"), duplicate("x-y")],
    },
    {
      name: "a key of a union that also accepts any key",
      filename,
      code: `type Open = { "x-y": number } | Record<string, number>;
export const a: Open[] = [{ "x-y": 1 }, { "x-y": 2 }];`,
      errors: [duplicate("x-y", 2)],
    },
    {
      name: "every copy after the first, templates included",
      filename,
      code: 'export const all = ["s16le", `s16le`, "s16le"];',
      errors: [duplicate("s16le"), duplicate("s16le")],
    },
    {
      name: "strings where any string is accepted",
      filename,
      code: `declare function say(text: string): void;
declare const value: unknown;
say("closed"); say("closed");
export const same = value === "open" || value === "open";`,
      errors: [duplicate("closed", 3), duplicate("open", 4)],
    },
    {
      name: "a union that also accepts any string",
      filename,
      code: `declare function say(level: "warn" | (string & {})): void;
say("warn"); say("warn");`,
      errors: [duplicate("warn", 2)],
    },
  ],
});

new RuleTester().run("no-duplicate-string without types", rule, {
  valid: [
    `import a from "./a.mjs";
export * from "./a.mjs";
export const same = (x, y) => typeof x === "function" && typeof y === "function";`,
  ],
  invalid: [
    {
      code: `export const keys = [{ "x-y": 1 }, { "x-y": 2 }];`,
      errors: [duplicate("x-y")],
    },
    {
      code: `export const run = (git) => [git("utf8"), git("utf8")];`,
      errors: [duplicate("utf8")],
    },
  ],
});
