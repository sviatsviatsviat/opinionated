// ESLint rule `quality/colocate-single-user`: an exported type or const that its
// own file never refers to, and that exactly one other file refers to, belongs
// in that file. What counts as a reference is in program-references.mjs; a test
// file does not use a declaration on behalf of the module. Classes and functions are not judged: a
// class has a file of its own whoever uses it.
import { dirname, relative } from "node:path";
import ts from "typescript";
import { isTestFile, referencingFiles, resolved, typeInformation } from "../helpers/index.mjs";

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "suggestion",
    docs: { description: "A type or const with a single user is declared in that user's file" },
    schema: [],
    messages: {
      apart: "{{name}} is used only by {{user}}; declare it there.",
    },
  },
  create(context) {
    const services = typeInformation(context);
    const { program } = services;
    const checker = program.getTypeChecker();

    return {
      Program(node) {
        const file = services.esTreeNodeToTSNodeMap.get(node);
        const module = checker.getSymbolAtLocation(file);
        if (module === undefined) return;
        for (const exported of checker.getExportsOfModule(module)) {
          const symbol = resolved(checker, exported);
          const declaration = symbol.declarations?.find(
            (candidate) => candidate.getSourceFile() === file && isTypeOrConst(candidate),
          );
          if (declaration === undefined) continue;
          const users = referencingFiles(program, symbol);
          if (users.includes(file)) continue;
          const others = users.filter((user) => !isTestFile(user));
          if (others.length !== 1) continue;
          context.report({
            node: services.tsNodeToESTreeNodeMap.get(declaration.name),
            messageId: "apart",
            data: {
              name: symbol.name,
              user: relative(dirname(file.fileName), others[0].fileName),
            },
          });
        }
      },
    };
  },
};

/** Whether the declaration is one the rule judges: an interface, a type alias or a const. */
const isTypeOrConst = (declaration) =>
  ts.isInterfaceDeclaration(declaration) ||
  ts.isTypeAliasDeclaration(declaration) ||
  ((ts.isVariableDeclaration(declaration) || ts.isBindingElement(declaration)) &&
    (ts.getCombinedNodeFlags(declaration) & ts.NodeFlags.Const) !== 0);

export default rule;
