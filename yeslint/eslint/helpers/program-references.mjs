// What the rules that judge exports share: which files of a type-checked
// program refer to a symbol. Imports and re-exports are not references, so
// passing a name through an index does not change who uses it.
import ts from "typescript";

/** Test files, whose references do not count as use by a module. */
const TEST_FILE = /\.test\.[cm]?[jt]sx?$/;

/** For each type-checked program, the files that refer to each symbol. */
const usersByProgram = new WeakMap();

/** Whether the source file is a test. */
export const isTestFile = (file) => TEST_FILE.test(file.fileName);

/** The type information a rule needs; throws, naming the rule, when there is none. */
export const typeInformation = (context) => {
  const services = context.sourceCode.parserServices;
  if (services?.program === undefined || services.program === null) {
    throw new Error(`${context.id} needs type information (parserOptions.project)`);
  }
  return services;
};

/** The symbol an alias such as an import stands for, or the symbol itself. */
export const resolved = (checker, symbol) =>
  (symbol.flags & ts.SymbolFlags.Alias) === 0 ? symbol : checker.getAliasedSymbol(symbol);

/** The source files of the program that refer to the symbol. */
export const referencingFiles = (program, symbol) => [...(usersIn(program).get(symbol) ?? [])];

const usersIn = (program) => {
  const cached = usersByProgram.get(program);
  if (cached !== undefined) return cached;
  const checker = program.getTypeChecker();
  const users = new Map();
  const visit = (node, file) => {
    if (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) return;
    if (ts.isIdentifier(node)) {
      // In `{ name }` the identifier's own symbol is the property, not the value read.
      const found = ts.isShorthandPropertyAssignment(node.parent)
        ? checker.getShorthandAssignmentValueSymbol(node.parent)
        : checker.getSymbolAtLocation(node);
      const symbol = found && resolved(checker, found);
      if (symbol && !symbol.declarations?.some((declaration) => declaration.name === node)) {
        users.set(symbol, (users.get(symbol) ?? new Set()).add(file));
      }
    }
    ts.forEachChild(node, (child) => visit(child, file));
  };
  for (const file of program.getSourceFiles()) {
    if (!file.isDeclarationFile && !program.isSourceFileFromExternalLibrary(file)) {
      visit(file, file);
    }
  }
  usersByProgram.set(program, users);
  return users;
};
