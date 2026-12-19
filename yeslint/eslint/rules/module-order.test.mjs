import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./module-order.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

const tester = new RuleTester({ languageOptions: { parser: tseslint.parser } });
const misplaced = (group, previous) => ({ messageId: "order", data: { group, previous } });

tester.run("module-order", rule, {
  valid: [
    {
      name: "every group in order",
      code: `import { x } from "./x.js";
export const A = 1;
const B = x;
export interface Options { size: number }
type Size = number;
export class Store {}
export function isSize(value: number): value is Size { return value > B; }
const double = (size: Size) => size * A;
function half(size: Size) { return size / 2; }
export { x };`,
    },
    {
      name: "a const that constructs a class of the file, and what needs that const",
      code: `class Schemas {}
export const schemas = new Schemas();
const first = [schemas];`,
    },
    {
      name: "a const that calls a function value while the module loads",
      code: `const make = () => 1;
const size = make();`,
    },
    {
      name: "a const that calls a function declaration above it while the module loads",
      code: `function size() { return 1; }
const first = size();`,
    },
    {
      name: "a const that constructs a class of the file inside a TypeScript wrapper",
      code: `class Store {}
const one = new Store() satisfies object;
const all = [new Store()] as const;
const sure = new Store()!;`,
    },
    {
      name: "ambient declarations, wherever they are",
      code: `const SIZE = 1;
interface Processor { port: number }
declare const rate: number;
export class Store {}
declare function register(name: string): void;
declare class Base {}`,
    },
    {
      name: "statements that declare nothing",
      code: `class Start {}
new Start();
export default Start;`,
    },
  ],
  invalid: [
    {
      name: "a const after a type",
      code: `type Size = number;
const A: Size = 1;`,
      errors: [misplaced("const", "type")],
    },
    {
      name: "a type after a class",
      code: `export class Store {}
interface Options { size: number }`,
      errors: [misplaced("type", "class")],
    },
    {
      name: "a class after a function",
      code: `function half(size: number) { return size / 2; }
export class Store {}`,
      errors: [misplaced("class", "private function")],
    },
    {
      name: "an exported function after a private one",
      code: `const half = (size: number) => size / 2;
export function twice(size: number) { return size * 2; }`,
      errors: [misplaced("exported function", "private function")],
    },
    {
      name: "a const that only uses the class inside a function body or as a type",
      code: `class Store {}
const makers = { store: () => new Store() };
const none: Store | null = null;`,
      errors: [misplaced("const", "class"), misplaced("const", "class")],
    },
    {
      name: "a const that names the class only in a wrapper's type",
      code: `class Store {}
const none = null as Store | null;`,
      errors: [misplaced("const", "class")],
    },
    {
      name: "a const that does not need the class before it",
      code: `class Store {}
export const SIZE = 1;`,
      errors: [misplaced("const", "class")],
    },
  ],
});
