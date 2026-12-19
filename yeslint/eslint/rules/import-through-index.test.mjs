import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { RuleTester } from "eslint";
import tseslint from "typescript-eslint";
import { afterAll, describe, it } from "vitest";
import rule from "./import-through-index.mjs";

RuleTester.afterAll = afterAll;
RuleTester.describe = describe;
RuleTester.it = it;

// An extensionless specifier is a directory or a file only on disk.
const root = mkdtempSync(join(tmpdir(), "through-index-"));
mkdirSync(join(root, "src/helpers/nested"), { recursive: true });
mkdirSync(join(root, "src/feature"));
writeFileSync(join(root, "src/shared.ts"), "");
writeFileSync(join(root, "package.json"), "{}");
// Data of kinds no list names, and a module whose specifier could name data.
for (const file of ["favicon.ico", "table.parquet", "LICENSE", "legacy.cjs"]) {
  writeFileSync(join(root, "src/helpers", file), "");
}
afterAll(() => rmSync(root, { recursive: true, force: true }));

const tester = new RuleTester({ languageOptions: { parser: tseslint.parser } });
const at = (code) => ({ code, filename: join(root, "src/feature/use.ts") });
const reported = (code, source) => ({
  ...at(code),
  errors: [{ messageId: "direct", data: { source } }],
});

const deep = (code, source) => ({
  ...at(code),
  errors: [{ messageId: "alias", data: { source } }],
});

tester.run("import-through-index", rule, {
  valid: [
    at('import a from "./a.js";'),
    at('import a from "./a";'),
    at('import a from "../helpers/index.js";'),
    at('import a from "../helpers";'),
    at('import a from "./nested/index";'),
    at('import a from "..";'),
    at('import a from "../..";'),
    at('import a from "../../other/index.js";'),
    at('import a from "../helpers/";'),
    at('import a from "some-package/deep/file.js";'),
    at('import a from "@/domain";'),
    at('import a from "@/domain/index.js";'),
    at('import a from "#domain";'),
    at('import a from "#/domain";'),
    at('import a from "~/domain/index";'),
    at('import data from "#domain/user/data.json";'),
    // Only listed prefixes besides #, @/ and ~/ are known to be aliases.
    at('import a from "@app/domain/user";'),
    { ...at('import a from "@app/domain";'), options: [{ aliasPrefixes: ["@app/"] }] },
    at('import data from "../../package.json";'),
    at('import icon from "../helpers/favicon.ico";'),
    at('import table from "../helpers/table.parquet";'),
    at('import text from "../helpers/LICENSE";'),
    // An alias cannot be looked up on disk, so its data goes by extension.
    at('import font from "@/assets/fonts/inter.woff2";'),
    at('import rows from "#domain/user/rows.csv";'),
    at("const a = import(name);"),
  ],
  invalid: [
    reported('import a from "../helpers/a.js";', "../helpers/a.js"),
    reported('import type { A } from "../shared.js";', "../shared.js"),
    reported('import a from "../shared";', "../shared"),
    reported('import "./nested/setup.js";', "./nested/setup.js"),
    reported('import a from "./nested/../../helpers/a.js";', "./nested/../../helpers/a.js"),
    reported('export * from "../helpers/a.js";', "../helpers/a.js"),
    reported('export { a } from "../helpers/a.js";', "../helpers/a.js"),
    reported('const a = import("../helpers/a.js");', "../helpers/a.js"),
    reported('type A = import("../helpers/a.js").A;', "../helpers/a.js"),
    reported('import a from "../helpers/user.service";', "../helpers/user.service"),
    reported('import a from "../helpers/legacy.cjs";', "../helpers/legacy.cjs"),
    // Past a directory's own index into the index of one of its children.
    reported('import a from "../helpers/nested/index.js";', "../helpers/nested/index.js"),
    reported('import a from "../helpers/nested";', "../helpers/nested"),
    reported('import a from "./nested/deeper/index.js";', "./nested/deeper/index.js"),
    reported('import a from "../../other/nested/index.js";', "../../other/nested/index.js"),
    deep('import a from "@/domain/file";', "@/domain/file"),
    deep('import a from "#domain/user";', "#domain/user"),
    deep('import a from "#domain/user/index.js";', "#domain/user/index.js"),
    deep('import a from "#/domain/user";', "#/domain/user"),
    deep('export * from "~/domain/user";', "~/domain/user"),
    deep('const a = import("#domain/../domain/user");', "#domain/../domain/user"),
    {
      ...deep('import a from "@app/domain/user";', "@app/domain/user"),
      options: [{ aliasPrefixes: ["@app/"] }],
    },
  ],
});
