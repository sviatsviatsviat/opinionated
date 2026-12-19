import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { ESLint } from "eslint";
import globals from "globals";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import yeslint from "@sviatsviatsviat/eslint-plugin-yeslint";

// A module that is out of order, in each module system.
const ES_MODULE = "export const used = () => LATE;\nconst LATE = 1;\n";
const COMMON_JS = "function late() {}\nconst LATE = 1;\nmodule.exports = [late, LATE];\n";
const MISORDERED = {
  "a.js": ES_MODULE,
  "a.mjs": ES_MODULE,
  "a.cjs": COMMON_JS,
  "a.ts": ES_MODULE,
  "a.mts": ES_MODULE,
  "a.cts": ES_MODULE,
};

let root;
let eslint;
beforeAll(async () => {
  root = await mkdtemp(join(tmpdir(), "recommended-"));
  for (const [name, text] of Object.entries(MISORDERED)) await writeFile(join(root, name), text);
  await writeFile(
    join(root, "tsconfig.json"),
    JSON.stringify({ compilerOptions: { module: "nodenext" }, include: ["*.ts", "*.?ts"] }),
  );
  eslint = new ESLint({
    cwd: root,
    overrideConfigFile: true,
    // As the README writes a project's config.
    overrideConfig: [
      ...yeslint.configs.recommended,
      {
        files: ["**/*.{ts,tsx,mts,cts}"],
        languageOptions: {
          parserOptions: { project: ["./tsconfig.json"], tsconfigRootDir: root },
        },
      },
      { files: ["**/*.cjs"], languageOptions: { globals: globals.node } },
    ],
  });
});
afterAll(() => rm(root, { recursive: true }));

describe("configs.recommended", () => {
  it.each(Object.keys(MISORDERED))("lints %s and orders its declarations", async (name) => {
    const [result] = await eslint.lintFiles([name]);
    const rules = result.messages.map((message) => message.ruleId);
    expect(rules).toContain("quality/module-order");
    expect(rules).not.toContain(null);
    expect(rules).not.toContain("no-undef");
  });

  it("allows require() in CommonJS only", async () => {
    const lint = async (filePath) => {
      const [result] = await eslint.lintText('const a = require("node:path");\n', {
        filePath: join(root, filePath),
      });
      return result.messages.map((message) => message.ruleId);
    };
    expect(await lint("a.cjs")).not.toContain("@typescript-eslint/no-require-imports");
    expect(await lint("a.js")).toContain("@typescript-eslint/no-require-imports");
  });

  it.each([
    ["no comment", "", ["jsdoc/require-jsdoc"]],
    ["an empty comment", "/** */\n", ["jsdoc/require-description"]],
    ["a stated meaning", "/** Does nothing. */\n", []],
  ])("asks what a function declaration means: %s", async (_, comment, expected) => {
    const [result] = await eslint.lintText(`${comment}export function noop() {}\n`, {
      filePath: join(root, "a.ts"),
    });
    const rules = result.messages.map((message) => message.ruleId);
    expect(rules.filter((rule) => rule.startsWith("jsdoc/"))).toEqual(expected);
  });

  it.each(["mts", "cts"])("judges a .test.%s file as it judges .test.ts", async (extension) => {
    const rulesFor = async (name) => {
      const config = await eslint.calculateConfigForFile(join(root, name));
      return ["quality/no-duplicate-string", "quality/no-unknown-domain-value"].filter(
        (rule) => config.rules[rule] !== undefined,
      );
    };
    expect(await rulesFor(`a.test.${extension}`)).toEqual(await rulesFor("a.test.ts"));
    expect(await rulesFor(`a.${extension}`)).toEqual(await rulesFor("a.ts"));
  });
});
