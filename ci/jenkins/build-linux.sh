#!/usr/bin/env bash
set -euo pipefail
mkdir -p dist
echo "== Native Linux tests =="
go test ./...
echo "== Linux shared library =="
CGO_ENABLED=1 go build -buildmode=c-shared -o dist/libupdater3000.so ./cmd/updater3000
echo "== C reference host =="
"${CC:?CI C compiler was not bootstrapped}" -std=c11 -Wall -Wextra -Werror -I include tools/reference_host.c -ldl -o dist/updater3000-reference-host
echo "Linux build passed."
