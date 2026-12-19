// ESLint rule `quality/module-order`: the top-level declarations of a module come
// in this order: consts, then types, then classes, then exported functions,
// then private functions. A const that holds a function counts as a function. A
// const that needs, while the module loads, a class, a function or another such
// late const declared above it may stay below that declaration. Imports,
// re-exports, ambient `declare` statements, which describe another scope, and
// statements that declare nothing are not judged.

/** The groups of declarations, in the order a module declares them. */
const groups = ["const", "type", "class", "exported function", "private function"];

const [constant, type, klass, exportedFunction, privateFunction] = groups.keys();

/** The node types of function values. */
const functionValues = new Set(["ArrowFunctionExpression", "FunctionExpression"]);

/** The TypeScript expressions that wrap a value; every other TypeScript node is a type position. */
const valueWrappers = new Set([
  "TSAsExpression",
  "TSInstantiationExpression",
  "TSNonNullExpression",
  "TSSatisfiesExpression",
  "TSTypeAssertion",
]);

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "suggestion",
    docs: {
      description:
        "Order a module's declarations: consts, types, classes, exported functions, private functions",
    },
    schema: [],
    messages: {
      order: "Declare this {{group}} before the {{previous}} declarations of the module.",
    },
  },
  create(context) {
    const sourceCode = context.sourceCode;
    return {
      "Program:exit"(program) {
        /** Whether the statement reads one of `variables` outside any function body, as the module loads. */
        const needs = (statement, variables) =>
          variables.some((variable) =>
            variable.references.some(({ identifier }) => {
              for (let node = identifier; node; node = node.parent) {
                if (node === statement) return true;
                if (isDeferred(node)) return false;
              }
              return false;
            }),
          );
        // What a const may follow: the classes, functions and late consts declared so far.
        const anchors = [];
        let latest = constant;
        for (const statement of program.body) {
          const exported = statement.type.startsWith("Export");
          const declaration = exported ? statement.declaration : statement;
          if (!declaration || declaration.declare) continue;
          const group = groupOf(declaration, exported);
          if (group === null) continue;
          const late = group === constant && needs(statement, anchors);
          if (late || group >= klass) {
            anchors.push(...sourceCode.getDeclaredVariables(declaration));
          }
          if (late) continue;
          if (group < latest) {
            context.report({
              node: declaration,
              messageId: "order",
              data: { group: groups[group], previous: groups[latest] },
            });
          } else {
            latest = group;
          }
        }
      },
    };
  },
};

/** The group of a declaration, or null when the rule does not judge it. */
const groupOf = (declaration, exported) => {
  const functionGroup = exported ? exportedFunction : privateFunction;
  switch (declaration.type) {
    case "VariableDeclaration":
      return declaration.declarations.some(({ init }) => functionValues.has(init?.type))
        ? functionGroup
        : constant;
    case "TSInterfaceDeclaration":
    case "TSTypeAliasDeclaration":
    case "TSEnumDeclaration":
      return type;
    case "ClassDeclaration":
      return klass;
    case "FunctionDeclaration":
    case "TSDeclareFunction":
      return functionGroup;
    default:
      return null;
  }
};

/** Whether what `node` holds is not read as the module loads: a function body or a type. */
const isDeferred = (node) =>
  functionValues.has(node.type) || (node.type.startsWith("TS") && !valueWrappers.has(node.type));

export default rule;
