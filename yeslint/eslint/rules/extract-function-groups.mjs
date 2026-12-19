// ESLint rule `quality/extract-function-groups`: a module-level function or
// class that is the only user of two or more private helper functions, used
// directly or through each other, forms a unit of its own. When that unit
// shares its file with other module-level functions or classes, it is
// reported at its entry: move the entry and its helpers to a module of their
// own. Only module-level declarations count; class members do not.

/** The kind of unit whose private helpers move with it. */
const FUNCTION = "function";

/** @type {import("eslint").Rule.RuleModule} */
const rule = {
  meta: {
    type: "suggestion",
    docs: {
      description:
        "Move a function and the private helpers only it uses to a module of their own when they share a file with other code",
    },
    schema: [],
    messages: {
      extract:
        "Move {{entry}} together with the private helpers only it uses ({{helpers}}) to a module of their own; this file also holds other code.",
    },
  },
  create(context) {
    const sourceCode = context.sourceCode;
    return {
      "Program:exit"(program) {
        const units = topLevelUnits(program);
        const byNode = new Map(units.map((unit) => [unit.node, unit]));
        /** The module-level unit a node sits in, or null at the top level outside any unit. */
        const ownerOf = (node) => {
          for (
            let current = node;
            current !== null && current !== undefined;
            current = current.parent
          ) {
            const unit = byNode.get(current);
            if (unit !== undefined) return unit;
          }
          return null;
        };
        // Which units use each private helper: every reference counts, a call or not.
        const usersOf = new Map();
        for (const unit of units) {
          if (unit.kind !== FUNCTION || unit.exported) continue;
          const [variable] = sourceCode.getDeclaredVariables(unit.node);
          if (variable === undefined) continue;
          const users = new Set();
          for (const reference of variable.references) {
            if (reference.init === true) continue;
            const owner = ownerOf(reference.identifier);
            if (owner !== unit) users.add(owner);
          }
          usersOf.set(unit, users);
        }
        const helpers = [...usersOf.keys()];
        /** The private helpers only `entry` uses, directly or through each other. */
        const groupOf = (entry) => {
          let group = new Set();
          const reach = (from) => {
            for (const helper of helpers) {
              if (!group.has(helper) && helper !== entry && usersOf.get(helper).has(from)) {
                group.add(helper);
                reach(helper);
              }
            }
          };
          reach(entry);
          let changed = true;
          while (changed) {
            changed = false;
            for (const helper of group) {
              const inside = [...usersOf.get(helper)].every(
                (user) => user === entry || group.has(user),
              );
              if (!inside) {
                group.delete(helper);
                changed = true;
              }
            }
            // Drop helpers that are no longer reached from the entry.
            const reached = new Set();
            const walk = (from) => {
              for (const helper of group) {
                if (!reached.has(helper) && usersOf.get(helper).has(from)) {
                  reached.add(helper);
                  walk(helper);
                }
              }
            };
            walk(entry);
            if (reached.size !== group.size) {
              group = reached;
              changed = true;
            }
          }
          return group;
        };
        for (const entry of units) {
          const group = groupOf(entry);
          if (group.size < 2) continue;
          const others = units.filter((unit) => unit !== entry && !group.has(unit));
          if (others.length === 0) continue;
          context.report({
            node: entry.id,
            messageId: "extract",
            data: {
              entry: entry.id.name,
              helpers: [...group].map((helper) => helper.id.name).join(", "),
            },
          });
        }
      },
    };
  },
};

/** A module-level function or class: its node, name and whether it is exported. */
function topLevelUnits(program) {
  const units = [];
  for (const statement of program.body) {
    const exported =
      statement.type === "ExportNamedDeclaration" || statement.type === "ExportDefaultDeclaration";
    const declaration = exported ? statement.declaration : statement;
    if (declaration === null || declaration === undefined) continue;
    if (declaration.type === "FunctionDeclaration" && declaration.id !== null) {
      units.push({ node: declaration, id: declaration.id, kind: FUNCTION, exported });
    } else if (declaration.type === "ClassDeclaration" && declaration.id !== null) {
      units.push({ node: declaration, id: declaration.id, kind: "class", exported });
    } else if (declaration.type === "VariableDeclaration") {
      for (const declarator of declaration.declarations) {
        const init = declarator.init;
        if (
          declarator.id.type === "Identifier" &&
          (init?.type === "ArrowFunctionExpression" || init?.type === "FunctionExpression")
        ) {
          units.push({ node: declarator, id: declarator.id, kind: FUNCTION, exported });
        }
      }
    }
  }
  return units;
}

export default rule;
