// ESLint rule `quality/no-unknown-domain-value`: the `unknown` type is a safety
// net only where a value is received from, or sent to, outside the module — a
// function parameter or return type. That is the shape of an error handler, a
// type guard. Where `unknown` is a property, variable, generic argument (in a
// signature too) or cast, it is a domain value flowing through the module and
// is forbidden; narrow it at the boundary. Where the rule applies is set by
// the ESLint config that enables it, so this rule only decides safety-net versus domain.
//
// A plain no-restricted-syntax selector cannot express this: it can only look
// down a node's subtree, not up at the function that owns a parameter or return.
// This small visitor walks up from each `unknown` keyword instead.
const parameterNodes = new Set([
  "TSTypeAnnotation",
  "TSParameterProperty",
  "Identifier",
  "RestElement",
  "ArrayPattern",
  "ObjectPattern",
  "AssignmentPattern",
]);
const ownerNodes = new Set([
  "TSFunctionType",
  "FunctionDeclaration",
  "FunctionExpression",
  "ArrowFunctionExpression",
  "TSDeclareFunction",
]);

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "suggestion",
    docs: {
      description:
        "The `unknown` type is only a safety net (a function parameter or return type); use a concrete type for domain values",
    },
    schema: [],
    messages: {
      domainUnknown:
        "This `unknown` is a domain value flowing through the module; narrow it to a concrete type. `unknown` is only a safety net as a function parameter or return type.",
    },
  },
  create(context) {
    return {
      TSUnknownKeyword(node) {
        if (isSafetyNet(node)) return;
        context.report({ node, messageId: "domainUnknown" });
      },
    };
  },
};

/** Whether `node` (a `TSUnknownKeyword`) is a function parameter or return type. */
const isSafetyNet = (node) => {
  let parent = node.parent;
  while (parent !== null && parent !== undefined) {
    if (ownerNodes.has(parent.type)) return true;
    if (!parameterNodes.has(parent.type)) return false;
    parent = parent.parent;
  }
  return false;
};

export default rule;
