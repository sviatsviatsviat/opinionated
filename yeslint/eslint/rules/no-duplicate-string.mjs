// ESLint rule `quality/no-duplicate-string`: a string written a second time in
// one file belongs in a constant. Strings the compiler already verifies are not
// counted: where the type expected at that place, or the type compared with, is
// a union of literals, or the string is a key or member name the expected type
// declares, a misspelled copy fails the type check. Nor are strings that name
// something rather than carry a value (import paths, class and type member
// names, literal types) and the results `typeof` is compared with. Without type
// information, as in plain JavaScript, only the last two apply.
// The empty string may repeat: a constant would say nothing more than `""`.
import ts from "typescript";

const equality = new Set(["==", "===", "!=", "!=="]);

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "suggestion",
    docs: { description: "A string is written once per file, in a constant" },
    schema: [],
    messages: {
      duplicate:
        "{{text}} is already written on line {{line}}; name it once in a constant and use that.",
    },
  },
  create(context) {
    const services = context.sourceCode.parserServices;
    const program = services?.program;
    const checker = program?.getTypeChecker();
    /** Line of the first counted copy of each string. */
    const firstLines = new Map();

    /** Whether the node is the key of an object literal or destructuring pattern. */
    const isPropertyKey = (node) => node.parent.type === "Property" && node.parent.key === node;
    /** Whether the node names a module, member or type instead of carrying a value. */
    const isName = (node) => {
      const { parent } = node;
      return (
        parent.type === "TSLiteralType" ||
        parent.type === "TSEnumMember" ||
        parent.type === "TSModuleDeclaration" ||
        parent.type === "TSExternalModuleReference" ||
        parent.type === "ImportAttribute" ||
        parent.source === node ||
        // The key of an object or destructuring pattern is a value unless a type declares it.
        (parent.key === node && !isPropertyKey(node)) ||
        parent.imported === node ||
        parent.exported === node ||
        parent.local === node
      );
    };
    /** Whether the node is compared with the result of `typeof`. */
    const isTypeofResult = ({ parent }) =>
      isEqualityTest(parent) &&
      [parent.left, parent.right].some(
        (side) => side.type === "UnaryExpression" && side.operator === "typeof",
      );

    /** The type that limits which strings may stand at the node, or undefined. */
    const expectedType = (node) => {
      const { parent } = node;
      const typeOf = (other) =>
        checker.getTypeAtLocation(services.esTreeNodeToTSNodeMap.get(other));
      if (isEqualityTest(parent)) {
        return typeOf(parent.left === node ? parent.right : parent.left);
      }
      if (parent.type === "SwitchCase") return typeOf(parent.parent.discriminant);
      return checker.getContextualType(services.esTreeNodeToTSNodeMap.get(node));
    };
    /** Whether `type` is a closed set of literals that holds `text`. */
    const isOneOfLiterals = (type, text) => {
      if (type === undefined) return false;
      const parts = (type.isUnion() ? type.types : [type]).filter(
        (part) => (part.flags & (ts.TypeFlags.Null | ts.TypeFlags.Undefined)) === 0,
      );
      const closed = ts.TypeFlags.Literal | ts.TypeFlags.BooleanLike;
      return (
        parts.every((part) => (part.flags & closed) !== 0) &&
        parts.some((part) => part.isStringLiteral() && part.value === text)
      );
    };
    /** Whether `type` declares the member `name` and does not also accept any other. */
    const declaresMember = (type, name) => {
      if (type === undefined) return false;
      const parts = type.isUnion() ? type.types : [type];
      return (
        parts.every(
          (part) => checker.getIndexTypeOfType(part, ts.IndexKind.String) === undefined,
        ) && parts.some((part) => checker.getPropertyOfType(part, name) !== undefined)
      );
    };
    /** The type whose members the keys of an object literal or destructuring pattern name. */
    const keyedType = (object) => {
      const tsNode = services.esTreeNodeToTSNodeMap.get(object);
      return object.type === "ObjectPattern"
        ? checker.getTypeAtLocation(tsNode)
        : checker.getContextualType(tsNode);
    };
    /** Whether the compiler rejects a misspelling of the string at this place. */
    const isCompilerChecked = (node, text) => {
      if (checker === undefined) return false;
      const { parent } = node;
      // `object["name"]` is checked when the object declares that member.
      if (parent.type === "MemberExpression" && parent.property === node) {
        const object = checker.getTypeAtLocation(services.esTreeNodeToTSNodeMap.get(parent.object));
        return checker.getPropertyOfType(object, text) !== undefined;
      }
      if (isPropertyKey(node)) {
        return declaresMember(keyedType(parent.parent), text);
      }
      return isOneOfLiterals(expectedType(node), text);
    };

    const count = (node, text) => {
      if (text === "") return;
      if (isName(node) || isTypeofResult(node) || isCompilerChecked(node, text)) return;
      const line = firstLines.get(text);
      if (line === undefined) {
        firstLines.set(text, node.loc.start.line);
        return;
      }
      context.report({
        node,
        messageId: "duplicate",
        data: { text: JSON.stringify(text), line },
      });
    };

    return {
      Literal(node) {
        if (typeof node.value === "string") count(node, node.value);
      },
      // A template without substitutions is a string written another way.
      TemplateLiteral(node) {
        if (node.expressions.length === 0 && node.parent.type !== "TaggedTemplateExpression") {
          count(node, node.quasis[0].value.cooked);
        }
      },
    };
  },
};

/** Whether the node tests two values for equality. */
const isEqualityTest = (node) => node.type === "BinaryExpression" && equality.has(node.operator);

export default rule;
