#!/usr/bin/env bash
# Install the repository's changelog release with its checksum-verifying installer.
set -euo pipefail

root=$(dirname "$0")/../..
changelog_version=$(cat "$root/.changelog-version")
CHANGELOG_VERSION="$changelog_version" sh "$root/changelog/install.sh"
