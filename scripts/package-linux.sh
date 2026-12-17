#!/usr/bin/env bash
set -euo pipefail

: "${VERSION:?VERSION is required}"
: "${PACKAGE_ARCH:?PACKAGE_ARCH is required}"

case "$PACKAGE_ARCH" in
  amd64|arm64) ;;
  *)
    echo "Unsupported Linux package architecture: $PACKAGE_ARCH" >&2
    exit 2
    ;;
esac

binary="dist/updater3000-linux-$PACKAGE_ARCH"
test -s "$binary"
command -v nfpm >/dev/null 2>&1 || {
  echo "nfpm is required (install github.com/goreleaser/nfpm/v2/cmd/nfpm)" >&2
  exit 127
}

mkdir -p dist/packages
config="$(mktemp)"
trap 'rm -f "$config"' EXIT

cat > "$config" <<EOF
name: updater3000
arch: $PACKAGE_ARCH
platform: linux
version: $VERSION
maintainer: FlushLabs
description: Standalone TUF-based application updater
vendor: FlushLabs
homepage: https://github.com/flushwhy/updater3000
license: Apache-2.0
contents:
  - src: $binary
    dst: /usr/bin/updater3000
    file_info:
      mode: 0755
  - src: LICENSE
    dst: /usr/share/doc/updater3000/copyright
    type: license
EOF

for packager in deb rpm apk archlinux; do
  echo "Packaging $PACKAGE_ARCH as $packager"
  nfpm package --config "$config" --packager "$packager" --target dist/packages/
done

count="$(find dist/packages -maxdepth 1 -type f | wc -l | tr -d ' ')"
if [[ "$count" -ne 4 ]]; then
  echo "Expected four Linux package formats, found $count" >&2
  exit 1
fi
