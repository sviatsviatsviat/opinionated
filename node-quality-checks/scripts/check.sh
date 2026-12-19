#!/usr/bin/env bash
set -euo pipefail

CDPATH='' cd -- "$(dirname -- "$0")/.."
node --test
node bin/node-check-pins.mjs
wat check versions.node changelog.format
