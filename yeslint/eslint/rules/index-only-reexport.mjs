// ESLint rule `quality/index-only-reexport`: only an index file re-exports, and
// only what its own directory holds, so that a name has one place to come from
// and an index shows what its directory contains. An index may re-export a file
// beside it or a child directory's index; nothing above it, deeper in a child,
// or from a package or path alias. Exporting an imported name is a re-export.
// Giving the name a new one with `as` is the exception, allowed everywhere.
import { posix } from "node:path";
import { isIndexSegment, isRelative, PARENT, segmentsOf, SEPARATOR } from "../helpers/index.mjs";

/** The file name of an index. */
const INDEX = /^index(\.d)?\.[cm]?[jt]sx?$/;

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "problem",
    docs: { description: "Only an index re-exports, and only what its directory holds" },
    schema: [],
    messages: {
      notIndex: "Only an index re-exports; import from {{source}} where the name is used.",
      beyond:
        "{{source}} is not a file of this directory or a child directory's index; an index re-exports only those.",
    },
  },
  create(context) {
    const isIndex = INDEX.test(posix.basename(context.filename.replaceAll("\\", SEPARATOR)));
    return {
      "Program:exit"(program) {
        const imported = importSources(program);
        for (const statement of program.body) {
          for (const source of reexportedSources(statement, imported)) {
            if (isIndex && isHeld(source)) continue;
            const messageId = isIndex ? "beyond" : "notIndex";
            context.report({ node: statement, messageId, data: { source } });
          }
        }
      },
    };
  },
};

/** For each name the module imports, where it comes from. */
const importSources = (program) =>
  new Map(
    program.body
      .filter((statement) => statement.type === "ImportDeclaration")
      .flatMap((statement) =>
        statement.specifiers.map((specifier) => [specifier.local.name, statement.source.value]),
      ),
  );

/** Where each thing the statement passes through under its own name comes from. */
const reexportedSources = (statement, imported) => {
  switch (statement.type) {
    case "ExportAllDeclaration":
      return statement.exported ? [] : [statement.source.value];
    case "ExportNamedDeclaration":
      return statement.specifiers
        .filter((specifier) => nameOf(specifier.local) === nameOf(specifier.exported))
        .map((specifier) => statement.source?.value ?? imported.get(specifier.local.name))
        .filter((source) => source !== undefined);
    case "ExportDefaultDeclaration":
      return [imported.get(statement.declaration.name)].filter((source) => source !== undefined);
    case "TSExportAssignment":
      return [imported.get(statement.expression.name)].filter((source) => source !== undefined);
    default:
      return [];
  }
};

/** The name of an export specifier's side, which may be written as a string. */
const nameOf = (node) => node.name ?? node.value;

/** Whether the specifier names a file of this directory or a child's index. */
const isHeld = (source) => {
  if (!isRelative(source)) return false;
  const [first, ...rest] = segmentsOf(source);
  if (first === PARENT) return false;
  return rest.length === 0 || (rest.length === 1 && isIndexSegment(rest[0]));
};

export default rule;
