#!/usr/bin/env bash
# Install the repository's Wat release with its checksum-verifying installer.
set -euo pipefail

wat_version=$(cat "$(dirname "$0")/../../.wat-version")
curl -fsSL "https://raw.githubusercontent.com/sviatsviatsviat/wat/${wat_version}/install.sh" |
    WAT_VERSION="$wat_version" sh
