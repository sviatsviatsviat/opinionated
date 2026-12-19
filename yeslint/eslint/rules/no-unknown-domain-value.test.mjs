import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./no-unknown-domain-value.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

const tester = new RuleTester({
  languageOptions: {
    parser: tseslint.parser,
    parserOptions: {
      projectService: { allowDefaultProject: ["*.ts"] },
      tsconfigRootDir: import.meta.dirname,
    },
  },
});
const filename = "fixture.ts";

tester.run("no-unknown-domain-value", rule, {
  valid: [
    {
      name: "an error handler parameter",
      filename,
      code: `export class Session { close(error: unknown): void {} }`,
    },
    {
      name: "a caught error in a .catch handler",
      filename,
      code: `export function run(): void { work().catch((error: unknown) => {}); }`,
    },
    {
      name: "a type guard input",
      filename,
      code: `export function isLevel(value: unknown): value is string { return typeof value === "string"; }`,
    },
    {
      name: "the JSON.stringify bridge, parameters and return",
      filename,
      code: `export const s = (value: unknown, replacer: (key: string, item: unknown) => unknown): string => JSON.stringify(value, replacer);`,
    },
    {
      name: "the word unknown inside a string literal is not the type",
      filename,
      code: `export const kind = "unknown-version";`,
    },
  ],
  invalid: [
    {
      name: "a domain property",
      filename,
      code: `export interface Fact { detail: unknown; }`,
      errors: [{ messageId: "domainUnknown" }],
    },
    {
      name: "a domain variable, with an allowed function return",
      filename,
      code: `export function parse(): unknown { let fields: unknown = 1; return fields; }`,
      errors: [{ messageId: "domainUnknown" }],
    },
    {
      name: "a generic argument",
      filename,
      code: `export type Open = Record<string, unknown>;`,
      errors: [{ messageId: "domainUnknown" }],
    },
    {
      name: "a generic argument in a signature",
      filename,
      code: `export const run = (work: () => Promise<unknown>): Promise<unknown> => work();`,
      errors: [{ messageId: "domainUnknown" }, { messageId: "domainUnknown" }],
    },
    {
      name: "an array parameter",
      filename,
      code: `export const count = (...args: unknown[]): number => args.length;`,
      errors: [{ messageId: "domainUnknown" }],
    },
    {
      name: "a cast through unknown",
      filename,
      code: `export const cast = (x: object): string => x as unknown as string;`,
      errors: [{ messageId: "domainUnknown" }],
    },
  ],
});
