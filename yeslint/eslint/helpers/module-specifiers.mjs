// What the rules about directories share: how a module specifier names a file
// relative to the file that imports it.
import { posix } from "node:path";

/** The last segment of a specifier that names a directory's index. */
const INDEX_SEGMENT = /^index(\.[cm]?[jt]sx?)?$/;

/** A specifier that is a path relative to the importing file. */
const RELATIVE = /^\.\.?(\/|$)/;

/** What separates the segments of a module specifier. */
export const SEPARATOR = "/";

/** The segment of a normalized path that leaves its directory. */
export const PARENT = "..";

/** Whether the specifier is a relative path; package names and path aliases are not. */
export const isRelative = (source) => RELATIVE.test(source);

/** The segments of the shortest form of a relative specifier. */
export const segmentsOf = (source) => posix.normalize(source).split(SEPARATOR);

/** Whether the segment names an index. */
export const isIndexSegment = (segment) => INDEX_SEGMENT.test(segment);
