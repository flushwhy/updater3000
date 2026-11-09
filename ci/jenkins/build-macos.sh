#!/usr/bin/env bash
set -euo pipefail

if [[ ! -f go.mod ]]; then
    echo "Go core is not present on this ref yet; macOS build is skipped during the prototype-to-core transition."
    exit 0
fi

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

echo "macOS build passed."
