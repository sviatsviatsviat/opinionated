import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./constant-case-literal.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

const tester = new RuleTester({ languageOptions: { parser: tseslint.parser } });
const notLiteral = (name) => ({ messageId: "notLiteral", data: { name } });

tester.run("constant-case-literal", rule, {
  valid: [
    { name: "a string", code: `const APP_ID = "dnd-production-studio";` },
    { name: "a number with separators", code: `const MAX_SEQ = 99_999_999;` },
    { name: "a regular expression", code: `const SAFE = /^[a-z0-9-]{1,40}$/;` },
    { name: "arithmetic on literals", code: `const MAX_BYTES = 16 * 1024 * 1024;` },
    { name: "a negative number", code: `const NONE = -1;` },
    { name: "the fixed globals", code: `const NO_LIMIT = Infinity; const UNSET = NaN;` },
    {
      name: "a constant-case member of a built-in",
      code: `const MAX_SEQ = Number.MAX_SAFE_INTEGER; const HALF_TURN = Math.PI;`,
    },
    {
      name: "another constant and a template over constants",
      code: `const SESSION = "s"; const RUN = \`\${SESSION}/runs\`; const NEXT = SESSION_COUNT + 1;`,
    },
    {
      name: "an array and an object of literals, typed as const",
      code: `const LEVELS = ["debug", "info"] as const;
const VERSION = { major: 1, minor: 1 } as const satisfies Record<string, number>;`,
    },
    {
      name: "a member of a constant",
      code: `const LIMITS = { min: 1 }; const MIN = LIMITS.min;`,
    },
    { name: "an instance in camelCase", code: `const videoChunk = new VideoChunkSchema();` },
    { name: "a variable, not a constant", code: `let COUNT = new Map();` },
    { name: "a destructured constant", code: `const { A_B } = load();` },
  ],
  invalid: [
    {
      name: "an instance",
      code: `const DESCRIPTOR_SCHEMAS = new DescriptorSchemas();`,
      errors: [notLiteral("DESCRIPTOR_SCHEMAS")],
    },
    {
      name: "a set of literals is still an instance",
      code: `const OWNER = new Set(["FunctionDeclaration"]);`,
      errors: [notLiteral("OWNER")],
    },
    { name: "a call", code: `const NOW = Date.now();`, errors: [notLiteral("NOW")] },
    { name: "a function", code: `const TO_HEX = (byte) => byte;`, errors: [notLiteral("TO_HEX")] },
    {
      name: "an object holding an instance",
      code: `const TYPES = { audio: new AudioBlockSchema() };`,
      errors: [notLiteral("TYPES")],
    },
    {
      name: "a template over a camelCase value",
      code: `const PATH = \`\${root}/runs\`;`,
      errors: [notLiteral("PATH")],
    },
    {
      name: "an object with a method",
      code: `const CODEC = { encode() { return 1; } };`,
      errors: [notLiteral("CODEC")],
    },
  ],
});
