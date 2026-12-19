import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./static-on-object.mjs";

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

tester.run("static-on-object", rule, {
  valid: [
    {
      name: "a plain data interface",
      filename,
      code: `interface Status { session: string; seconds: number }
export class Panel { static html(status: Status): string { return status.session; } }`,
    },
    {
      name: "primitives and unknown",
      filename,
      code: `export class Names { static next(name: string, error: unknown): string { return name + String(error); } }`,
    },
    {
      name: "a nullable object is not a union of variants",
      filename,
      code: `interface View { id: string }
export class Choice { static decide(view: View | null): string { return view?.id ?? ""; } }`,
    },
    {
      name: "language and browser types",
      filename,
      code: `export class Bytes { static decode(input: Uint8Array, list: readonly string[]): number { return input.length + list.length; } }`,
    },
    {
      name: "an object with behavior after the first parameter",
      filename,
      code: `interface Port { report(text: string): void }
export class Block { static make(name: string, port: Port): void { port.report(name); } }`,
    },
    {
      name: "instance methods and constructors",
      filename,
      code: `interface Storage { dir(name: string): Storage }
export class Folder { constructor(root: Storage) { root.dir("a"); } open(root: Storage): Storage { return root.dir("b"); } }`,
    },
  ],
  invalid: [
    {
      name: "an interface with methods",
      filename,
      code: `interface Storage { dir(name: string): Storage }
export class Session { static open(root: Storage, id: string): Storage { return root.dir(id); } }`,
      errors: [{ messageId: "object", data: { method: "open", type: "Storage" } }],
    },
    {
      name: "a class instance, in a static arrow function",
      filename,
      code: `class Folder { readonly name = "a"; }
export class Run { static create = (folder: Folder): string => folder.name; }`,
      errors: [{ messageId: "object", data: { method: "create", type: "Folder" } }],
    },
    {
      name: "a discriminated union of plain data interfaces",
      filename,
      code: `interface Audio { type: "audio"; frames: number }
interface Video { type: "video"; mime: string }
type Descriptor = Audio | Video;
export class Block { static encode(descriptor: Descriptor): string { return descriptor.type; } }`,
      errors: [{ messageId: "union", data: { method: "encode", type: "Descriptor" } }],
    },
  ],
});
