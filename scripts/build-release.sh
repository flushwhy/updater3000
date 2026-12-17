#!/usr/bin/env bash
set -euo pipefail

: "${GOOS:?GOOS is required}"
: "${GOARCH:?GOARCH is required}"
: "${ASSET:?ASSET is required}"

mkdir -p dist

output="dist/updater3000-${ASSET}"
if [[ "$GOOS" == "windows" ]]; then
  output+=".exe"
fi

if [[ "$GOARCH" == "arm" ]]; then
  export GOARM="${GOARM:-7}"
fi

echo "Building updater3000 for ${GOOS}/${GOARCH}${GOARM:+ (GOARM=${GOARM})}"
CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
  go build -trimpath -buildvcs=false -ldflags="-s -w" \
  -o "$output" ./cmd/updater3000

test -s "$output"
