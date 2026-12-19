// What the rules share.
export { isDataFile, isDirectory } from "./disk.mjs";
export { isIndexSegment, isRelative, PARENT, segmentsOf, SEPARATOR } from "./module-specifiers.mjs";
export { isTestFile, referencingFiles, resolved, typeInformation } from "./program-references.mjs";
