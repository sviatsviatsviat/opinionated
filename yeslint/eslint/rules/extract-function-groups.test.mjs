import { RuleTester } from "eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./extract-function-groups.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

const tester = new RuleTester({ languageOptions: { ecmaVersion: 2024, sourceType: "module" } });
const extract = (entry, helpers) => ({
  messageId: "extract",
  data: { entry, helpers },
});

tester.run("extract-function-groups", rule, {
  valid: [
    {
      name: "a group that is the whole file",
      code: `const isText = (v) => typeof v === "string";
const isCount = (v) => Number.isSafeInteger(v);
export function check(f) { return isText(f.a) && isCount(f.b); }`,
    },
    {
      name: "a single private helper",
      code: `const isText = (v) => typeof v === "string";
function check(f) { return isText(f.a); }
export class Block { make(f) { return check(f); } }`,
    },
    {
      name: "helpers shared by two users",
      code: `const isText = (v) => typeof v === "string";
const isCount = (v) => Number.isSafeInteger(v);
export function a(f) { return isText(f) && isCount(f); }
export function b(f) { return isText(f); }`,
    },
    {
      name: "exported helpers are not private",
      code: `export const isText = (v) => typeof v === "string";
export const isCount = (v) => Number.isSafeInteger(v);
export function check(f) { return isText(f) && isCount(f); }
export function other() {}`,
    },
  ],
  invalid: [
    {
      name: "two private helpers used only by one function beside other code",
      code: `const isText = (v) => typeof v === "string";
const isCount = (v) => Number.isSafeInteger(v);
function check(f) { return isText(f.a) && isCount(f.b); }
export class Block { make(f) { return check(f); } }`,
      errors: [extract("check", "isText, isCount")],
    },
    {
      name: "helpers reached through each other count as one group",
      code: `function leaf(v) { return v > 0; }
function middle(v) { return leaf(v) && leaf(-v); }
export function entry(v) { return middle(v); }
export function other() {}`,
      errors: [extract("entry", "middle, leaf")],
    },
    {
      name: "a helper passed as a callback is still used by its owner",
      code: `const isText = (v) => typeof v === "string";
const isCount = (v) => Number.isSafeInteger(v);
export function all(list) { return list.every(isText) && list.every(isCount); }
export function other() {}`,
      errors: [extract("all", "isText, isCount")],
    },
  ],
});
