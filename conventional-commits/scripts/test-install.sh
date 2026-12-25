#!/usr/bin/env bash
# Tests install.sh against made-up releases: curl and uname are stand-ins, so
# nothing is downloaded.
set -euo pipefail

CDPATH='' cd -- "$(dirname -- "$0")/.."

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() {
    printf 'test-install.sh: %s\n%s\n' "$1" "$(<"$tmp/output")" >&2
    exit 1
}

mkdir "$tmp/bin"
cat >"$tmp/bin/curl" <<'STUB'
#!/bin/sh
# Called as curl -fsSL -o <file> <url>.
case $4 in
"https://api.github.com/repos/sviatsviatsviat/opinionated/releases?per_page=100") cp "$RELEASES/releases.json" "$3" ;;
https://github.com/sviatsviatsviat/opinionated/releases/download/conventional-commits/*) cp "$RELEASES/${4##*/download/conventional-commits/}" "$3" ;;
*) exit 22 ;;
esac
STUB
cat >"$tmp/bin/uname" <<'STUB'
#!/bin/sh
case $1 in
-s) echo "$TEST_OS" ;;
-m) echo "$TEST_ARCH" ;;
esac
STUB
chmod +x "$tmp/bin/curl" "$tmp/bin/uname"

unset CONVENTIONAL_COMMITS_VERSION CONVENTIONAL_COMMITS_INSTALL_DIR
export RELEASES=$tmp/releases TEST_OS=Linux TEST_ARCH=x86_64 HOME=$tmp/home
add_release() {
    local version=$1 target=$2 stage=$tmp/stage
    mkdir -p "$stage" "$RELEASES/$version"
    printf '#!/bin/sh\necho %s %s\n' "$version" "$target" >"$stage/conventional-commits"
    tar -C "$stage" -czf "$RELEASES/$version/conventional-commits_${version}_${target}.tar.gz" conventional-commits
    (cd "$RELEASES/$version" && sha256sum ./*.tar.gz >sha256sums.txt)
}
add_release v0.1.0 linux_amd64
add_release v0.2.0 linux_amd64
add_release v0.2.0 darwin_arm64
printf '[\n  {"tag_name": "yeslint/v9.0.0"},\n  {"tag_name": "conventional-commits/v0.2.0"},\n  {"tag_name": "conventional-commits/v0.1.0"}\n]\n' >"$RELEASES/releases.json"

run_install() {
    env PATH="$tmp/bin:$PATH" "$@" sh install.sh >"$tmp/output" 2>&1
}

expect_installed() {
    local file=$1 want=$2
    [[ $("$file") == "$want" ]] || fail "$file is not $want"
}

expect_failure() {
    local want=$1
    shift
    if run_install "$@"; then
        fail "install.sh succeeded, want: $want"
    fi
    grep -qF -- "$want" "$tmp/output" || fail "want: $want"
    expect_installed "$HOME/.local/bin/conventional-commits" 'v0.1.0 linux_amd64'
}

run_install || fail 'the newest release does not install'
expect_installed "$HOME/.local/bin/conventional-commits" 'v0.2.0 linux_amd64'
grep -qF "Add $HOME/.local/bin to your PATH" "$tmp/output" || fail 'no hint about PATH'

run_install TEST_OS=Darwin TEST_ARCH=arm64 CONVENTIONAL_COMMITS_INSTALL_DIR="$tmp/other dir" || fail 'macOS does not install'
expect_installed "$tmp/other dir/conventional-commits" 'v0.2.0 darwin_arm64'

run_install CONVENTIONAL_COMMITS_VERSION=v0.1.0 || fail 'a chosen version does not replace the installed one'
expect_installed "$HOME/.local/bin/conventional-commits" 'v0.1.0 linux_amd64'

expect_failure 'unsupported OS MINGW64_NT' TEST_OS=MINGW64_NT
expect_failure 'unsupported architecture riscv64' TEST_ARCH=riscv64
expect_failure 'cannot download' CONVENTIONAL_COMMITS_VERSION=v9.9.9
cp "$RELEASES"/v0.1.0/conventional-commits_v0.1.0_linux_{amd64,arm64}.tar.gz
expect_failure 'sha256sums.txt has no entry for conventional-commits_v0.1.0_linux_arm64.tar.gz' CONVENTIONAL_COMMITS_VERSION=v0.1.0 TEST_ARCH=aarch64
mkdir -p "$tmp/taken/conventional-commits"
expect_failure "$tmp/taken/conventional-commits is a directory" CONVENTIONAL_COMMITS_INSTALL_DIR="$tmp/taken"

printf 'x' >>"$RELEASES/v0.2.0/conventional-commits_v0.2.0_linux_amd64.tar.gz"
expect_failure 'checksum mismatch for conventional-commits_v0.2.0_linux_amd64.tar.gz'
printf '[{"tag_name": "yeslint/v9.0.0"}]\n' >"$RELEASES/releases.json"
expect_failure 'cannot find the newest release; set CONVENTIONAL_COMMITS_VERSION'
