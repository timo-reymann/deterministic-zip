#!/usr/bin/env bash
set -euo pipefail

# Packages the built binaries from dist/ into the release archives the
# 0install feed points at: one zip per platform, named
# deterministic-zip-<version>-<os>-<arch>.zip with the binary at the root.
#
# Usage: scripts/package-release.sh <version>
# The version is the release version without the leading v, for example 1.2.0.
# Requires: zip. Run it after make build.

cd "$(dirname "$0")/.."

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 <version>"
  echo "The version is the release version without the leading v, for example 1.2.0."
  exit 1
fi

version="$1"

for file in dist/deterministic-zip_*; do
  case "$file" in
    *.sha256) continue ;;
  esac
  stem="$(basename "$file")"
  stem="${stem%.exe}"
  # The 0install feed's run command expects the binary under its canonical
  # name at the archive root, not under the platformed dist name.
  case "$stem" in
    *windows*) name="deterministic-zip.exe" ;;
    *) name="deterministic-zip" ;;
  esac
  work="$(mktemp -d)"
  cp "$file" "$work/$name"
  (cd "$work" && zip -q "$OLDPWD/dist/deterministic-zip-${version}-${stem#deterministic-zip_}.zip" "$name")
  rm -rf "$work"
done
