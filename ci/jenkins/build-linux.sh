#!/usr/bin/env bash
set -euo pipefail

if [[ ! -f go.mod ]]; then
    echo "Go core is not present on this ref yet; Linux build is skipped during the prototype-to-core transition."
    exit 0
fi

mkdir -p dist

echo "== Native Linux tests =="
go test ./...

echo "== Linux shared library =="
CGO_ENABLED=1 go build -buildmode=c-shared -o dist/libupdater3000.so ./cmd/updater3000

echo "== C reference host =="
cc -std=c11 -Wall -Wextra -Werror -I include tools/reference_host.c -ldl -o dist/updater3000-reference-host

echo "Linux build passed."
