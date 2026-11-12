#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local
mkdir -p dist

echo "== macOS tests =="
go test ./...
go vet ./...

echo "== macOS executable =="
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/updater3000 ./cmd/updater3000
if dist/updater3000 --help >/dev/null 2>&1; then
  echo "expected usage exit status" >&2
  exit 1
else
  status=$?
  test "$status" -eq 2
fi

echo "macOS build passed."
