// ESLint rule `quality/no-unused-export`: an exported interface, type alias,
// enum or class that no other file refers to is not exported. A test file does
// not use a declaration on behalf of the module. The option `entries` lists the
// files whose exports are a public API, relative to the working directory:
// what they declare or re-export is used outside the program. Only the files of
// the type-checked program are seen. Functions and consts are not judged. A
// project that gives its JavaScript type information (allowJs) can turn the
// rule on for it too, where it judges classes.
import { resolve } from "node:path";
import ts from "typescript";
import { isTestFile, referencingFiles, resolved, typeInformation } from "../helpers/index.mjs";

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "suggestion",
    docs: { description: "A type or class that no other file uses is not exported" },
    schema: [
      {
        type: "object",
        properties: { entries: { type: "array", items: { type: "string" } } },
        additionalProperties: false,
      },
    ],
    messages: {
      unused: "{{name}} is exported but no other file uses it; do not export it.",
    },
  },
  create(context) {
    const services = typeInformation(context);
    const { program } = services;
    const checker = program.getTypeChecker();
    const entries = context.options[0]?.entries ?? [];

    return {
      Program(node) {
        const file = services.esTreeNodeToTSNodeMap.get(node);
        if (file.isDeclarationFile) return;
        const published = publishedSymbols(program, entries, context.cwd);
        for (const exported of exportsOf(checker, file)) {
          const symbol = resolved(checker, exported);
          const declaration = symbol.declarations?.find(
            (candidate) => candidate.getSourceFile() === file && isTypeDeclaration(candidate),
          );
          if (declaration === undefined || published.has(symbol)) continue;
          const users = referencingFiles(program, symbol);
          if (users.some((user) => user !== file && !isTestFile(user))) continue;
          context.report({
            node: services.tsNodeToESTreeNodeMap.get(declaration.name ?? declaration),
            messageId: "unused",
            data: { name: exported.name },
          });
        }
      },
    };
  },
};

/** The symbols the entry files export, which code outside the program uses. */
const publishedSymbols = (program, entries, cwd) => {
  const checker = program.getTypeChecker();
  return new Set(
    entries
      .map((entry) => program.getSourceFile(resolve(cwd, entry)))
      .filter((file) => file !== undefined)
      .flatMap((file) => exportsOf(checker, file))
      .map((exported) => resolved(checker, exported)),
  );
};

/** What the file exports; a script, which is not a module, exports nothing. */
const exportsOf = (checker, file) => {
  const module = checker.getSymbolAtLocation(file);
  return module === undefined ? [] : checker.getExportsOfModule(module);
};

/** Whether the declaration is one the rule judges: one that declares a type. */
const isTypeDeclaration = (declaration) =>
  ts.isInterfaceDeclaration(declaration) ||
  ts.isTypeAliasDeclaration(declaration) ||
  ts.isEnumDeclaration(declaration) ||
  ts.isClassDeclaration(declaration);

export default rule;
