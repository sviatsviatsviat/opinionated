// ESLint rule `quality/constant-case-literal`: a constant named in constant case
// (`MAX_SEQ`, `MODULE_ID`) holds a literal value. Constant case tells the
// reader the name stands for a fixed value written in the code, so a constant
// that holds an instance, a function or anything computed at run time is
// named in camelCase instead. A value counts as literal when it is built only
// from literals (strings, numbers, booleans, null, regular expressions,
// `undefined`, `Infinity`, `NaN`), other constant-case names and members, and
// operators, templates, arrays and plain objects over those; type assertions
// around it do not change that. The rule reads syntax only, so it needs no
// type information.

/** Constant case: upper-case words joined by underscores. */
const CONSTANT_CASE = /^[A-Z][A-Z0-9]*(?:_[A-Z0-9]+)*$/;
/** The global names that stand for a fixed value, as literals do. */
const fixedGlobals = new Set(["undefined", "Infinity", "NaN"]);
/** Wrappers that only tell the compiler about a value; the value is their `expression`. */
const typeOnly = new Set([
  "TSAsExpression",
  "TSSatisfiesExpression",
  "TSNonNullExpression",
  "TSTypeAssertion",
]);

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "suggestion",
    docs: { description: "A constant-case name holds a literal value" },
    schema: [],
    messages: {
      notLiteral:
        "{{name}} is in constant case but does not hold a literal value; name it in camelCase.",
    },
  },
  create(context) {
    return {
      "VariableDeclaration[kind='const'] > VariableDeclarator[id.type='Identifier']"(node) {
        if (node.init === null || !CONSTANT_CASE.test(node.id.name)) return;
        if (isLiteralValue(node.init)) return;
        context.report({ node: node.id, messageId: "notLiteral", data: { name: node.id.name } });
      },
    };
  },
};

/** Whether `node` is built only from literals and constant-case names. */
const isLiteralValue = (node) => {
  if (typeOnly.has(node.type)) return isLiteralValue(node.expression);
  switch (node.type) {
    case "Literal":
      return true;
    case "Identifier":
      return CONSTANT_CASE.test(node.name) || fixedGlobals.has(node.name);
    case "TemplateLiteral":
      return node.expressions.every(isLiteralValue);
    case "UnaryExpression":
      return isLiteralValue(node.argument);
    case "BinaryExpression":
    case "LogicalExpression":
      return isLiteralValue(node.left) && isLiteralValue(node.right);
    case "ConditionalExpression":
      return [node.test, node.consequent, node.alternate].every(isLiteralValue);
    case "MemberExpression":
      // A constant-case member is a constant of its object, such as `Number.MAX_SAFE_INTEGER`.
      if (!node.computed && CONSTANT_CASE.test(node.property.name)) return true;
      return isLiteralValue(node.object) && (!node.computed || isLiteralValue(node.property));
    case "SpreadElement":
      return isLiteralValue(node.argument);
    case "ArrayExpression":
      return node.elements.every((element) => element === null || isLiteralValue(element));
    case "ObjectExpression":
      return node.properties.every((property) =>
        property.type === "Property"
          ? property.kind === "init" &&
            !property.method &&
            (!property.computed || isLiteralValue(property.key)) &&
            isLiteralValue(property.value)
          : isLiteralValue(property),
      );
    default:
      return false;
  }
};

export default rule;
