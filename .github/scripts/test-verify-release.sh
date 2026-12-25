#!/usr/bin/env bash
# Tests verify-release.sh against a temporary repository with the files it reads,
# right and deliberately wrong.
set -euo pipefail

script=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)/verify-release.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

failures=0
fail() {
    printf 'FAIL: %s\n' "$1" >&2
    failures=$((failures + 1))
}

# A repository with the layout of a release of the tool "demo" at demo/v1.2.3.
repo=$tmp/repo
mkdir -p "$repo/.github/scripts" "$repo/.claude-plugin" "$repo/demo/plugin/.claude-plugin"
cp "$script" "$repo/.github/scripts/verify-release.sh"
write_files() {
    printf '{"name": "demo", "version": "%s"}\n' "${plugin_version:-1.2.3}" >"$repo/demo/plugin/.claude-plugin/plugin.json"
    printf '{"metadata": {"version": %s}, "plugins": [{"name": "other", "source": {"ref": "other/v9.9.9"}}, {"name": "demo", "source": {"ref": "%s"}}]}\n' \
        "${marketplace_version:-\"3\"}" "${entry_ref:-demo/v1.2.3}" >"$repo/.claude-plugin/marketplace.json"
    printf 'package main\n\nconst requiredMarketplace = %s\n' "${constant:-3}" >"$repo/demo/main.go"
}
write_files
git -C "$repo" init -q
git -C "$repo" -c user.name=t -c user.email=t@example.com add -A
git -C "$repo" -c user.name=t -c user.email=t@example.com commit -q -m release
git -C "$repo" tag demo/v1.2.3
later=$(git -C "$repo" rev-parse HEAD)

# verify <name> <exit status> <text that must appear in the output> [tag]
# Writes the files from the variables the caller set, commits them as the tagged
# commit, runs the script and clears the variables.
verify() {
    local name=$1 want=$2 text=$3 tag=${4:-demo/v1.2.3} output status=0
    git -C "$repo" checkout -q --detach "$later"
    write_files
    git -C "$repo" -c user.name=t -c user.email=t@example.com commit -q -a --allow-empty -m release
    git -C "$repo" tag -f demo/v1.2.3 >/dev/null
    output=$(bash "$repo/.github/scripts/verify-release.sh" demo "$tag" 2>&1) || status=$?
    if [[ $status -ne $want || $output != *"$text"* ]]; then
        fail "${name}: exit ${status}, wanted ${want} with '${text}'; got: ${output}"
    fi
    plugin_version='' marketplace_version='' entry_ref='' constant=''
}

verify 'right files' 0 'marketplace_tag=marketplace/v3'
verify 'a tag of another tool' 1 'the tag is not demo/vX.Y.Z' other/v1.2.3
verify 'a tag that is not a version' 1 'the tag is not demo/vX.Y.Z' demo/v1.2
plugin_version=1.2.4 verify 'wrong plugin version' 1 'the version of the plugin wants the tag demo/v1.2.4'
entry_ref=demo/v1.2.2 verify 'wrong entry ref' 1 'is at demo/v1.2.2, not at the tag'
marketplace_version='"4"' verify 'wrong marketplace version' 1 'requires the marketplace 3, but the marketplace is at 4'
constant=4 verify 'wrong constant' 1 'requires the marketplace 4, but the marketplace is at 3'
marketplace_version=3 verify 'a marketplace version that is a number' 1 'has no version in metadata, written as a string'
marketplace_version='"v3"' verify 'a marketplace version that is not whole' 1 'is not a whole number'

# The tag marketplace/v3 on another commit stops the release; on the same commit, as
# after a release that failed halfway, it does not, lightweight or annotated.
git -C "$repo" tag marketplace/v3 "$later"
verify 'the marketplace tag on another commit' 1 'marketplace/v3 is already on'
git -C "$repo" tag -d marketplace/v3 >/dev/null
git -C "$repo" checkout -q --detach "$later"
write_files
git -C "$repo" -c user.name=t -c user.email=t@example.com commit -q -a --allow-empty -m release
git -C "$repo" tag -f demo/v1.2.3 >/dev/null
git -C "$repo" tag marketplace/v3
output=$(bash "$repo/.github/scripts/verify-release.sh" demo demo/v1.2.3 2>&1) || fail "the marketplace tag on the same commit: ${output}"
[[ $output == *'marketplace_tag=marketplace/v3'* ]] || fail "the marketplace tag on the same commit: got ${output}"
git -C "$repo" tag -d marketplace/v3 >/dev/null
git -C "$repo" -c user.name=t -c user.email=t@example.com tag -a -m annotated marketplace/v3
output=$(bash "$repo/.github/scripts/verify-release.sh" demo demo/v1.2.3 2>&1) || fail "an annotated marketplace tag on the same commit: ${output}"
[[ $output == *'marketplace_tag=marketplace/v3'* ]] || fail "an annotated marketplace tag on the same commit: got ${output}"

# Two constants are as wrong as none.
git -C "$repo" tag -d marketplace/v3 >/dev/null
printf 'const requiredMarketplace = 3\n' >>"$repo/demo/main.go"
output=$(bash "$repo/.github/scripts/verify-release.sh" demo demo/v1.2.3 2>&1) && fail 'two constants passed'
[[ $output == *'exactly one const requiredMarketplace'* ]] || fail "two constants: got ${output}"

if [[ $failures -ne 0 ]]; then
    exit 1
fi
