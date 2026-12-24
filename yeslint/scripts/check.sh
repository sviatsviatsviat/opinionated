#!/usr/bin/env bash
set -euo pipefail

CDPATH='' cd -- "$(dirname -- "$0")/.."
pnpm run typecheck
pnpm run lint
pnpm run knip
pnpm run jscpd
pnpm run format:check
pnpm run test
wat check versions.node
changelog check npm
(cd .. && wat check)
