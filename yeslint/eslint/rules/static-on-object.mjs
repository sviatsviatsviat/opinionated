// ESLint rule `quality/static-on-object`: a static method whose first parameter
// is an object of this repository with behavior (a class instance or an
// interface with methods) does work that belongs to that object or to the
// class that holds it. One whose first parameter is a union of this
// repository's classes or interfaces, such as a discriminated union, is a
// polymorphic method written as a static that dispatches on the variant.
// Both are reported at the method's name. Plain data objects (interfaces and
// type literals with properties only), primitives, and the types of
// declaration files are not.
import ts from "typescript";

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "suggestion",
    docs: {
      description:
        "A static method must not take an object with behavior, or a union of objects, as its first parameter",
    },
    schema: [],
    messages: {
      object:
        "{{method}} is static but works on the {{type}} it takes first; make it a method of {{type}}, or of the class that holds it.",
      union:
        "{{method}} is static but takes the union {{type}} first; make it a method of each variant instead of dispatching on it.",
    },
  },
  create(context) {
    const services = context.sourceCode.parserServices;
    const program = services?.program;
    if (program === undefined || program === null) {
      throw new Error("quality/static-on-object needs type information (parserOptions.project)");
    }
    const checker = program.getTypeChecker();

    /** Whether the type is declared in a source file of this repository, not a declaration file or a library. */
    const declaredHere = (type) =>
      (type.getSymbol()?.getDeclarations() ?? []).some((declaration) => {
        const file = declaration.getSourceFile();
        return !file.isDeclarationFile && !program.isSourceFileFromExternalLibrary(file);
      });
    /** Whether the type is a class instance or an interface with at least one method. */
    const hasBehavior = (type) =>
      (type.getSymbol()?.getDeclarations() ?? []).some(ts.isClassDeclaration) ||
      checker
        .getPropertiesOfType(type)
        .some((property) =>
          (property.getDeclarations() ?? []).some(
            (declaration) =>
              ts.isMethodSignature(declaration) || ts.isMethodDeclaration(declaration),
          ),
        );
    const isObject = (type) => (type.flags & ts.TypeFlags.Object) !== 0;

    /** Which message the first parameter's type calls for, or null when it is allowed. */
    const verdict = (type) => {
      const parts = (type.isUnion() ? type.types : [type]).filter(
        (part) => (part.flags & (ts.TypeFlags.Null | ts.TypeFlags.Undefined)) === 0,
      );
      const own = parts.every((part) => isObject(part) && declaredHere(part));
      if (parts.length >= 2 && own) return "union";
      if (parts.length === 1 && own && hasBehavior(parts[0])) return "object";
      return null;
    };

    const check = (fn, key) => {
      const [first] = fn.params;
      if (first === undefined) return;
      const type = checker.getTypeAtLocation(services.esTreeNodeToTSNodeMap.get(first));
      const messageId = verdict(type);
      if (messageId === null) return;
      context.report({
        node: key,
        messageId,
        data: { method: context.sourceCode.getText(key), type: checker.typeToString(type) },
      });
    };

    return {
      "MethodDefinition[static=true]"(node) {
        check(node.value, node.key);
      },
      "PropertyDefinition[static=true]"(node) {
        const value = node.value;
        if (value?.type === "ArrowFunctionExpression" || value?.type === "FunctionExpression") {
          check(value, node.key);
        }
      },
    };
  },
};

export default rule;
