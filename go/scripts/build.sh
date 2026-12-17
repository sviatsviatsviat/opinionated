#!/usr/bin/env bash
# Builds bin/custom-gcl, the golangci-lint that includes the linters of this
# module as plugins, unless the build of the same inputs is there. Building
# clones golangci-lint at the version in .custom-gcl.yml.
set -euo pipefail

CDPATH='' cd -- "$(dirname -- "$0")/.."
want=$({
    cat .custom-gcl.yml go.mod go.sum
    find . -path ./bin -prune -o -type f -name '*.go' -print0 | LC_ALL=C sort -z | xargs -0 cat
} | cksum)
if [[ -x bin/custom-gcl && -f bin/custom-gcl.stamp && $(<bin/custom-gcl.stamp) == "$want" ]]; then
    exit 0
fi
golangci-lint custom
printf '%s\n' "$want" >bin/custom-gcl.stamp
