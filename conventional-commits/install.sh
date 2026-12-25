#!/bin/sh
# Installs the conventional-commits CLI from a GitHub Release, without Go.
#
#   curl -fsSL https://raw.githubusercontent.com/sviatsviatsviat/opinionated/main/conventional-commits/install.sh | sh
#
# Environment:
#   CONVENTIONAL_COMMITS_VERSION      version to install, such as v0.1.0. Default:
#                                     the newest release, pre-releases included.
#   CONVENTIONAL_COMMITS_INSTALL_DIR  directory to put conventional-commits in.
#                                     Default: $HOME/.local/bin.
#
# The script downloads the archive of the release for this machine, checks it
# against the release's sha256sums.txt and installs only the binary. It supports
# Linux and macOS; on Windows, download the .zip from the release page.
set -eu

repo=sviatsviatsviat/opinionated

fail() {
    printf 'install.sh: %s\n' "$*" >&2
    exit 1
}

download() {
    if command -v curl >/dev/null 2>&1; then
        curl -fsSL -o "$2" "$1"
    elif command -v wget >/dev/null 2>&1; then
        wget -q -O "$2" "$1"
    else
        fail 'curl or wget is required'
    fi
}

sha256_of() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | cut -d ' ' -f 1
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$1" | cut -d ' ' -f 1
    else
        fail 'sha256sum or shasum is required'
    fi
}

case $(uname -s) in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) fail "unsupported OS $(uname -s); download a binary from https://github.com/$repo/releases" ;;
esac

case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) fail "unsupported architecture $(uname -m)" ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM

version=${CONVENTIONAL_COMMITS_VERSION:-}
if [ -z "$version" ]; then
    # The repository releases other projects too, so /releases/latest may be one
    # of those. The list is newest first.
    download "https://api.github.com/repos/$repo/releases?per_page=100" "$tmp/releases.json" ||
        fail "cannot list the releases of $repo (GitHub API rate limit?); set CONVENTIONAL_COMMITS_VERSION"
    version=$(grep -o '"tag_name"[[:space:]]*:[[:space:]]*"conventional-commits/v[^"]*"' "$tmp/releases.json" | head -n 1 | sed 's|.*"conventional-commits/||; s|"$||')
    [ -n "$version" ] || fail 'cannot find the newest release; set CONVENTIONAL_COMMITS_VERSION'
fi

archive="conventional-commits_${version}_${os}_${arch}.tar.gz"
base="https://github.com/$repo/releases/download/conventional-commits/$version"

printf 'Downloading conventional-commits %s for %s/%s\n' "$version" "$os" "$arch"
download "$base/$archive" "$tmp/$archive" || fail "cannot download $base/$archive"
download "$base/sha256sums.txt" "$tmp/sha256sums.txt" || fail "cannot download $base/sha256sums.txt"

want=$(awk -v name="./$archive" '$2 == name {print $1}' "$tmp/sha256sums.txt")
[ -n "$want" ] || fail "sha256sums.txt has no entry for $archive"
got=$(sha256_of "$tmp/$archive")
[ "$got" = "$want" ] || fail "checksum mismatch for $archive: want $want, got $got"

tar -xzf "$tmp/$archive" -C "$tmp" conventional-commits
dir=${CONVENTIONAL_COMMITS_INSTALL_DIR:-$HOME/.local/bin}
[ ! -d "$dir/conventional-commits" ] || fail "$dir/conventional-commits is a directory"
mkdir -p "$dir"
# Moving within the directory keeps a running conventional-commits from being overwritten
# half way, which a direct copy over it would do.
cp "$tmp/conventional-commits" "$dir/.conventional-commits.new"
chmod 0755 "$dir/.conventional-commits.new"
mv -f "$dir/.conventional-commits.new" "$dir/conventional-commits"

printf 'Installed %s\n' "$dir/conventional-commits"
case ":$PATH:" in
*":$dir:"*) ;;
*) printf 'Add %s to your PATH to run conventional-commits.\n' "$dir" ;;
esac
