import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./index-only-reexport.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

const tester = new RuleTester({ languageOptions: { parser: tseslint.parser } });
const index = (code) => ({ code, filename: "src/index.ts" });
const other = (code) => ({ code, filename: "src/other.ts" });
const notIndex = (source) => ({ messageId: "notIndex", data: { source } });
const beyond = (source) => ({ messageId: "beyond", data: { source } });

tester.run("index-only-reexport", rule, {
  valid: [
    index('export { A } from "./a.js";'),
    index('export * from "./..config.js";'),
    index('export * from "./nested";'),
    index('export * from "./nested/index.js";'),
    index('import { A } from "./a.js"; export { A };'),
    other('import { A } from "./a.js"; export const b = new A();'),
    other("const A = 1; export { A }; export default A;"),
    other('import type { A } from "../a.js"; export type Mine = A;'),
    {
      name: "a new name given with as, in any file and from anywhere",
      ...other(`export { A as B } from "some-package";
export * as lib from "../lib.js";
import { C } from "@/domain";
export { C as D };`),
    },
  ],
  invalid: [
    { ...other('export { A } from "./a.js";'), errors: [notIndex("./a.js")] },
    { ...other('export type { A } from "./a.js";'), errors: [notIndex("./a.js")] },
    { ...other('export * from "some-package";'), errors: [notIndex("some-package")] },
    {
      name: "imported, then exported, whatever the order or the kind of import",
      ...other(`export { A };
import { A } from "./a.js";
import b from "./b.js";
import * as c from "./c.js";
export default b;
export { c };`),
      errors: [notIndex("./a.js"), notIndex("./b.js"), notIndex("./c.js")],
    },
    {
      name: "only the specifiers that keep their name",
      ...other('export { A, B as C } from "./a.js";'),
      errors: [notIndex("./a.js")],
    },
    { ...index('export { A } from "../a.js";'), errors: [beyond("../a.js")] },
    { ...index('export * from "..";'), errors: [beyond("..")] },
    { ...index('export * from "./nested/a.js";'), errors: [beyond("./nested/a.js")] },
    { ...index('export * from "./a/b/index.js";'), errors: [beyond("./a/b/index.js")] },
    {
      ...index('export * from "./nested/../../index.js";'),
      errors: [beyond("./nested/../../index.js")],
    },
    { ...index('export * from "some-package";'), errors: [beyond("some-package")] },
    { ...index('export { A } from "@/domain";'), errors: [beyond("@/domain")] },
    { ...index('import { A } from "../a.js"; export { A };'), errors: [beyond("../a.js")] },
  ],
});
