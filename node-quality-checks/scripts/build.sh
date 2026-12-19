#!/usr/bin/env bash
set -euo pipefail

CDPATH='' cd -- "$(dirname -- "$0")/.."
mkdir -p dist
install -m 755 bin/node-check-pins.mjs dist/node-check-pins.mjs
