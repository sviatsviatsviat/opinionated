// The yeslint ESLint plugin: its rules under the `quality/` prefix and
// `configs.recommended`, the flat config the projects share. The config
// leaves to each project what only the project knows: `parserOptions` (its
// tsconfig), `ignores` and `globals`.
import comments from "@eslint-community/eslint-plugin-eslint-comments/configs";
import js from "@eslint/js";
import jsdoc from "eslint-plugin-jsdoc";
import tseslint from "typescript-eslint";
import pkg from "../package.json" with { type: "json" };
import {
  colocateSingleUser,
  constantCaseLiteral,
  extractFunctionGroups,
  importThroughIndex,
  indexOnlyReexport,
  moduleOrder,
  noDuplicateString,
  noUnknownDomainValue,
  noUnusedExport,
  staticOnObject,
} from "./rules/index.mjs";

/** The source files the type-aware rules read. */
const TYPESCRIPT = "**/*.{ts,tsx,mts,cts}";
/** Tests, which spell expected values out and cast to build invalid input. */
const TESTS = "**/*.test.{ts,tsx,mts,cts,mjs}";
/** Every source file the rules judge. */
const SOURCES = "**/*.{ts,tsx,mts,cts,js,mjs,cjs}";
/** The severity of every rule the config turns on: a finding fails the lint. */
const ERROR = "error";
/** The member-ordering value that leaves a kind of declaration unordered. */
const NEVER = "never";

// Declarations whose meaning must be stated in a /** */ comment: every
// function declaration, every module-level interface, type alias, const and
// class, and every interface and class member except constructors.
const documentedDeclarations = [
  "FunctionDeclaration",
  "ClassDeclaration",
  "ClassBody > PropertyDefinition",
  "ClassBody > MethodDefinition:not([kind='constructor'])",
  "TSInterfaceDeclaration",
  "TSInterfaceBody > TSPropertySignature",
  "TSInterfaceBody > TSMethodSignature",
  "Program > TSTypeAliasDeclaration",
  "ExportNamedDeclaration > TSTypeAliasDeclaration",
  "Program > VariableDeclaration[kind='const']",
  "ExportNamedDeclaration > VariableDeclaration[kind='const']",
  "TSModuleBlock > VariableDeclaration[kind='const']",
];

/** The plugin; `configs` is set below, because the configs refer to the plugin. */
const plugin = {
  meta: { name: pkg.name, version: pkg.version },
  rules: {
    "colocate-single-user": colocateSingleUser,
    "constant-case-literal": constantCaseLiteral,
    "extract-function-groups": extractFunctionGroups,
    "import-through-index": importThroughIndex,
    "index-only-reexport": indexOnlyReexport,
    "module-order": moduleOrder,
    "no-duplicate-string": noDuplicateString,
    "no-unknown-domain-value": noUnknownDomainValue,
    "no-unused-export": noUnusedExport,
    "static-on-object": staticOnObject,
  },
  configs: {},
};

const quality = { quality: plugin };

plugin.configs.recommended = [
  {
    // A disable comment that no longer suppresses anything is an error.
    linterOptions: { reportUnusedDisableDirectives: ERROR },
  },
  js.configs.recommended,
  ...tseslint.configs.strictTypeChecked,
  ...tseslint.configs.stylisticTypeChecked,
  // Every eslint-disable must name its rules and say why.
  comments.recommended,
  {
    rules: {
      "@eslint-community/eslint-comments/require-description": ERROR,
      "@eslint-community/eslint-comments/no-unlimited-disable": ERROR,
      "@typescript-eslint/consistent-type-imports": ERROR,
      "@typescript-eslint/no-import-type-side-effects": ERROR,
      "max-classes-per-file": [ERROR, 1],
      "@typescript-eslint/switch-exhaustiveness-check": ERROR,
      "@typescript-eslint/no-unused-vars": [ERROR, { argsIgnorePattern: "^_" }],
      eqeqeq: [ERROR, "always"],
    },
  },
  {
    files: [TYPESCRIPT],
    ignores: [TESTS],
    plugins: { jsdoc },
    rules: {
      "jsdoc/require-jsdoc": [ERROR, { contexts: documentedDeclarations }],
      "jsdoc/require-description": [ERROR, { contexts: documentedDeclarations }],
    },
  },
  {
    // Need type information, which only the TypeScript sources have.
    files: [TYPESCRIPT],
    plugins: quality,
    rules: {
      "quality/static-on-object": ERROR,
      "quality/colocate-single-user": ERROR,
      "quality/no-unused-export": ERROR,
    },
  },
  {
    // `unknown` is a safety net only as a function parameter or return type.
    // Tests cast to build invalid input.
    files: [TYPESCRIPT],
    ignores: [TESTS],
    plugins: quality,
    rules: {
      "quality/no-unknown-domain-value": ERROR,
    },
  },
  {
    files: [SOURCES],
    // Tests spell expected values out, and config files are declarative data.
    ignores: [TESTS, "*.config.{js,ts}"],
    plugins: quality,
    rules: {
      "quality/no-duplicate-string": ERROR,
    },
  },
  {
    files: [SOURCES],
    plugins: quality,
    rules: {
      "quality/extract-function-groups": ERROR,
      "quality/constant-case-literal": ERROR,
      "quality/module-order": ERROR,
      "quality/import-through-index": ERROR,
      "quality/index-only-reexport": ERROR,
      "@typescript-eslint/member-ordering": [
        ERROR,
        {
          classes: [
            "signature",
            "field",
            ["get", "set", "accessor"],
            "constructor",
            "public-method",
            "protected-method",
            ["private-method", "#private-method"],
          ],
          interfaces: NEVER,
          typeLiterals: NEVER,
        },
      ],
    },
  },
  {
    // Plain JavaScript is not part of a tsconfig project.
    files: ["**/*.{js,mjs,cjs}"],
    ...tseslint.configs.disableTypeChecked,
  },
  {
    // The TypeScript parser setup above reads every file as an ES module.
    // CommonJS imports with require().
    files: ["**/*.cjs"],
    languageOptions: { sourceType: "commonjs" },
    rules: { "@typescript-eslint/no-require-imports": "off" },
  },
];

export default plugin;
