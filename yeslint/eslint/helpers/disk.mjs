// What the file system holds where a relative module specifier points.
import { statSync } from "node:fs";

/** The extensions of the files that are modules. */
const CODE_FILE = /\.[cm]?[jt]sx?$/i;

/** Whether a directory, whose index the specifier then means, is at `path`. */
export const isDirectory = (path) =>
  statSync(path, { throwIfNoEntry: false })?.isDirectory() ?? false;

/** Whether a file that is not a module is at `path`. */
export const isDataFile = (path) =>
  !CODE_FILE.test(path) && (statSync(path, { throwIfNoEntry: false })?.isFile() ?? false);
