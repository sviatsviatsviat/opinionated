#!/usr/bin/env bash
set -euo pipefail

CDPATH='' cd -- "$(dirname -- "$0")/.."
pnpm run typecheck
pnpm run lint
pnpm run knip
pnpm run jscpd
pnpm run format:check
pnpm run test
wat check versions.node changelog.format
node ../node-quality-checks/bin/node-check-pins.mjs
(cd .. && wat check)
