import { defineConfig } from "eslint/config";
import globals from "globals";
import quality from "./eslint/index.mjs";

export default defineConfig(
  {
    ignores: ["coverage/", "node_modules/"],
  },
  ...quality.configs.recommended,
  {
    // The recommended config type-checks only TypeScript and lints plain
    // JavaScript without type information.
    files: ["**/*.{ts,tsx,mts,cts}"],
    languageOptions: {
      parserOptions: {
        project: ["./tsconfig.node.json"],
        tsconfigRootDir: import.meta.dirname,
      },
    },
  },
  {
    // quality/no-unused-export on this package's own JavaScript too, which
    // needs the type information tsconfig.node.json gives it.
    files: ["**/*.mjs"],
    languageOptions: {
      parserOptions: {
        project: ["./tsconfig.node.json"],
        tsconfigRootDir: import.meta.dirname,
      },
    },
    rules: {
      "quality/no-unused-export": "error",
    },
  },
  {
    // Everything this package ships runs in Node.
    files: ["**/*.{js,mjs}"],
    languageOptions: {
      globals: globals.node,
    },
  },
);
