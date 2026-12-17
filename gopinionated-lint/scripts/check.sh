#!/usr/bin/env bash
set -euo pipefail

run_quietly() {
    local output status
    if output=$("$@" 2>&1); then
        return 0
    else
        status=$?
        printf '%s failed (exit %d)\n' "$*" "$status" >&2
        if [[ -n $output ]]; then
            printf '%s\n' "$output" >&2
        fi
        return "$status"
    fi
}

check_deadcode() {
    local findings
    # deadcode exits successfully when it finds unreachable functions.
    findings=$(go run golang.org/x/tools/cmd/deadcode@v0.53.0 -test ./...) || return "$?"
    if [[ -n $findings ]]; then
        printf '%s\n' "$findings" >&2
        return 1
    fi
}

CDPATH='' cd -- "$(dirname -- "$0")/.."
run_quietly go mod tidy -diff
run_quietly go vet ./...
run_quietly go test ./...
run_quietly ./scripts/build.sh
run_quietly bin/custom-gcl run ./...
run_quietly check_deadcode
# deadexport fails on an exported name that no non-test code uses, or a func,
# const or var that only its own package uses, which deadcode and unused let
# pass.
run_quietly go run ./cmd/deadexport .
# cohesion fails on a cohesive unit that is not in a file of its own. The two
# flags are the limits from which a unit needs that file.
run_quietly go run ./cmd/cohesion -min-helpers 2 -min-lines 40 .
run_quietly pnpm dlx jscpd@5.4.3 --config .jscpd.json .
# commentchurn prints the comments that changed since origin/main where the code
# did not, with paths from the repository root, where GitHub resolves its
# annotations. Not run_quietly, which would discard the warnings, which do not
# fail the check; an unknown base does.
go run ./cmd/commentchurn ..
