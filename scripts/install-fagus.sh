#!/usr/bin/env bash
# Installs Fagus, the PDF engine, as "fagus" in ${FAGUS_INSTALL_DIR:-$HOME/.local/bin}.
# The version and the SHA-256 of each release asset are pinned here; bump them together.
# Usage: bash scripts/install-fagus.sh
# Keep it bash 3.2 compatible (macOS).
set -euo pipefail

version=1.5.1

fail() {
  printf 'install-fagus: %s\n' "$1" >&2
  exit 1
}

unsupported() {
  fail "unsupported platform: $1. Supported: macOS and glibc Linux, on arm64 or x86_64. Other builds: https://github.com/nforst/fagus/releases/tag/v$version"
}

platform="$(uname -s) $(uname -m)"
case $platform in
  "Darwin arm64")
    asset=fagus-aarch64-apple-darwin
    checksum=e7d1680b03d834343b1811b7ae8eae65f3fff026737b5175c71f88706844040c
    ;;
  "Darwin x86_64")
    asset=fagus-x86_64-apple-darwin
    checksum=0a2eeaf6dcf9cb23de5690d6aeb3fe7cc677d751b4205dc6981b87d77f80fcab
    ;;
  "Linux aarch64" | "Linux arm64")
    asset=fagus-aarch64-unknown-linux-gnu
    checksum=55f1def56806f5d95f2c72ef1067128ef4e9fb0e0bfd2b579f5e730ec42bc763
    ;;
  "Linux x86_64")
    asset=fagus-x86_64-unknown-linux-gnu
    checksum=712d221eecca767c142141bdeb798a681a9cce028a6561df605ff18c6f7df896
    ;;
  *) unsupported "$platform" ;;
esac

# The Linux assets above need glibc.
if [[ $platform == Linux* ]] && ldd --version 2>&1 | grep -qi musl; then
  unsupported "$platform with musl"
fi

dir=${FAGUS_INSTALL_DIR:-$HOME/.local/bin}
url=https://github.com/nforst/fagus/releases/download/v$version/$asset

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -fsSL --retry 3 -o "$tmp/fagus" "$url" || fail "download failed: $url"

if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/fagus")
else
  actual=$(shasum -a 256 "$tmp/fagus")
fi
actual=${actual%% *}
[[ $actual == "$checksum" ]] || fail "checksum mismatch for $asset: expected $checksum, got $actual"

mkdir -p "$dir"
chmod 755 "$tmp/fagus"
mv -f "$tmp/fagus" "$dir/fagus"

printf 'Installed %s\n' "$dir/fagus"
"$dir/fagus" --version
