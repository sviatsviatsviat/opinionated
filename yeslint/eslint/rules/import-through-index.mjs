// ESLint rule `quality/import-through-index`: a file of another directory is
// imported only through that directory's index, so that the index decides what
// the directory offers. A path may climb any number of directories and then
// step down into one: past it lie the indexes of its children, which are for it
// to offer. Judged: relative paths in imports, re-exports,
// `import()` and import types. A file beside the importer is imported directly.
// A path alias may name only a top-level directory, meaning its index, so that
// it reaches no further than a relative path. `#`, `#/`, `@/` and `~/` start an
// alias; the option `aliasPrefixes` lists a project's others, which look like
// package names. Package names and data files are not judged. On a relative
// path a data file is any file found on disk that is not JavaScript or
// TypeScript. An alias cannot be looked up there, so behind one a data file is
// known by its extension.
import { dirname, resolve } from "node:path";
import {
  isDataFile,
  isDirectory,
  isIndexSegment,
  isRelative,
  PARENT,
  segmentsOf,
} from "../helpers/index.mjs";

/** The extensions by which data and assets are known behind an alias. */
const ALIASED_DATA_FILE =
  /\.(json[5c]?|ya?ml|toml|xml|[ct]sv|txt|mdx?|html|pdf|s?css|sass|less|svg|png|jpe?g|gif|webp|avif|ico|bmp|woff2?|[ot]tf|eot|mp[34]|webm|ogg|wav|wasm)$/i;

/** How the aliases that cannot be taken for a package name start. */
const ALIAS_PREFIXES = ["#/", "#", "@/", "~/"];

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "problem",
    docs: { description: "Another directory is imported only through its index" },
    schema: [
      {
        type: "object",
        properties: { aliasPrefixes: { type: "array", items: { type: "string" } } },
        additionalProperties: false,
      },
    ],
    messages: {
      alias: "{{source}} reaches past a top-level directory; an alias may name only its index.",
      direct:
        "{{source}} reaches into another directory; import from that directory's index, at most one directory down.",
    },
  },
  create(context) {
    const prefixes = [...(context.options[0]?.aliasPrefixes ?? []), ...ALIAS_PREFIXES];
    const judge = (node) => {
      const source = node?.value;
      if (typeof source !== "string") return;
      const messageId = problemWith(source, prefixes, dirname(context.filename));
      if (messageId !== null) context.report({ node, messageId, data: { source } });
    };
    return {
      ImportDeclaration: (node) => judge(node.source),
      ExportAllDeclaration: (node) => judge(node.source),
      ExportNamedDeclaration: (node) => judge(node.source),
      ImportExpression: (node) => judge(node.source),
      // The parser versions differ in where an import type keeps its path.
      TSImportType: (node) => judge(node.source ?? node.argument?.literal),
    };
  },
};

/** The message for what is wrong with the specifier, or null when nothing is. */
const problemWith = (source, prefixes, directory) => {
  if (isRelative(source)) return isAllowed(source, directory) ? null : "direct";
  const prefix = prefixes.find((candidate) => source.startsWith(candidate));
  if (prefix === undefined) return null;
  return isTopLevel(source.slice(prefix.length)) ? null : "alias";
};

/** Whether what follows an alias prefix names a top-level directory, its index or data. */
const isTopLevel = (path) => {
  const segments = segmentsOf(path).filter((segment) => segment !== "");
  const [, second] = segments;
  if (segments.length <= 1 || ALIASED_DATA_FILE.test(segments.at(-1))) return true;
  return segments.length === 2 && isIndexSegment(second);
};

/** Whether the specifier names a file beside the importer, a reachable index or data. */
const isAllowed = (source, directory) => {
  const segments = segmentsOf(source).filter((segment) => segment !== "");
  // A normalized path climbs first, so what is left is what it steps down into.
  const down = segments.filter((segment) => segment !== PARENT);
  const last = down.at(-1);
  if (last === undefined || isDataFile(resolve(directory, source))) return true;
  const beside = down.length === 1 && segments.length === 1;
  if (isIndexSegment(last)) return down.length <= 2;
  return beside || (down.length === 1 && isDirectory(resolve(directory, source)));
};

export default rule;
