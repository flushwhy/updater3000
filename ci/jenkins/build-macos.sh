#!/usr/bin/env bash
set -euo pipefail


# Let Go select the repository's pinned toolchain instead of trusting the host version.
export GOTOOLCHAIN=go1.25.0

mkdir -p dist

echo "== Go toolchain =="
go version

echo "== Native macOS tests =="
go test ./...

echo "== macOS dynamic library =="
CGO_ENABLED=1 go build -buildmode=c-shared -o dist/libupdater3000.dylib ./cmd/updater3000

echo "== C reference host =="
cc -std=c11 -Wall -Wextra -Werror -I include tools/reference_host.c -o dist/updater3000-reference-host
cc -std=c11 -Wall -Wextra -Werror -I include tools/abi_smoke.c -o dist/updater3000-abi-smoke
dist/updater3000-abi-smoke "$(pwd)/dist/libupdater3000.dylib"

echo "macOS build passed."
