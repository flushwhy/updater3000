#!/usr/bin/env bash
set -euo pipefail
mkdir -p dist
: "${CC:=cc}"
command -v "$CC" >/dev/null 2>&1 || { echo "A native C compiler (cc) is required on the Linux runner." >&2; exit 127; }

echo "== Native Linux tests =="
go test ./...
echo "== Linux shared library =="
CGO_ENABLED=1 go build -buildmode=c-shared -o dist/libupdater3000.so ./cmd/updater3000
echo "== C reference host =="
"$CC" -std=c11 -Wall -Wextra -Werror -I include tools/reference_host.c -ldl -o dist/updater3000-reference-host
"$CC" -std=c11 -Wall -Wextra -Werror -I include tools/abi_smoke.c -ldl -o dist/updater3000-abi-smoke
dist/updater3000-abi-smoke "$(pwd)/dist/libupdater3000.so"
echo "Linux build passed."
