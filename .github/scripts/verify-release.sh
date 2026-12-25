#!/usr/bin/env bash
# Checks that the versions of a tool's release agree, before anything is published.
#
#   verify-release.sh <tool> <tag>
#
# The tag is <tool>/vX.Y.Z and names the commit being released. It must agree with
# the version of the plugin, the ref of the plugin's entry in the marketplace, and
# the marketplace version that the tool requires, which is the tag marketplace/vN
# that the release creates on the same commit. Run it from a clone with all tags.
#
# A tag marketplace/vN that is already on the commit passes, as after a release that
# failed halfway; on another commit it stops the release. On success it prints
# marketplace_tag=marketplace/vN to stdout, for $GITHUB_OUTPUT.
set -euo pipefail

fail() {
    printf 'refusing to release %s: %s\n' "${tag:-}" "$1" >&2
    exit 1
}

if [[ $# -ne 2 ]]; then
    printf 'usage: %s <tool> <tag>\n' "$0" >&2
    exit 2
fi
tool=$1
tag=$2

[[ $tool =~ ^[a-z][a-z0-9-]*$ ]] || fail "the tool name '${tool}' is not lower case letters, digits and dashes"
[[ $tag =~ ^${tool}/v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || fail "the tag is not ${tool}/vX.Y.Z"

CDPATH='' cd -- "$(dirname -- "$0")/../.."

# Claude Code updates the plugin only when its version changes.
plugin_json=${tool}/plugin/.claude-plugin/plugin.json
version=$(jq -er '.version | strings' "$plugin_json") || fail "${plugin_json} has no version"
[[ $tag == "${tool}/v${version}" ]] || fail "the version of the plugin wants the tag ${tool}/v${version}"

marketplace_json=.claude-plugin/marketplace.json
ref=$(jq -er --arg tool "$tool" '[.plugins[] | select(.name == $tool)] | if length == 1 then .[0].source.ref | strings else error("not one entry") end' "$marketplace_json") ||
    fail "${marketplace_json} does not have exactly one entry ${tool} with a ref"
[[ $ref == "$tag" ]] || fail "the entry ${tool} in the marketplace is at ${ref}, not at the tag"

number=$(jq -er '.metadata.version | strings' "$marketplace_json") || fail "${marketplace_json} has no version in metadata, written as a string"
[[ $number =~ ^[1-9][0-9]*$ ]] || fail "the version of the marketplace '${number}' is not a whole number"

constants=$(grep -E '^const requiredMarketplace = [0-9]+$' "${tool}/main.go" || true)
[[ -n $constants && $constants != *$'\n'* ]] || fail "${tool}/main.go must have exactly one const requiredMarketplace = N"
required=${constants##* }
[[ $required == "$number" ]] || fail "${tool} requires the marketplace ${required}, but the marketplace is at ${number}"

marketplace_tag=marketplace/v${number}
commit=$(git rev-parse --verify "refs/tags/${tag}^{commit}") || fail "the tag ${tag} is not in this clone"
if taken=$(git rev-parse -q --verify "refs/tags/${marketplace_tag}^{commit}"); then
    [[ $taken == "$commit" ]] || fail "the tag ${marketplace_tag} is already on ${taken}, not on ${commit}: raise the marketplace version"
fi

printf 'marketplace_tag=%s\n' "$marketplace_tag"
