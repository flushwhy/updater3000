#!/usr/bin/env bash
set -euo pipefail

mkdir -p dist

echo "== Shell syntax =="
bash -n ci/jenkins/analyze.sh ci/jenkins/build-linux.sh ci/jenkins/build-macos.sh

echo "== Secret scanning =="
if ! command -v gitleaks >/dev/null 2>&1; then
    echo "gitleaks is required on every analysis agent; see docs/ci/jenkins.md." >&2
    exit 127
fi
gitleaks git . --redact --exit-code 1

if [[ ! -f go.mod ]]; then
    echo "Go core is not present on this ref yet; Go-specific analysis is skipped. Shell and secret checks still ran."
    exit 0
fi

echo "== Go toolchain =="
go version

echo "== Formatting =="
mapfile -t go_files < <(git ls-files '*.go')
if (("${#go_files[@]}" > 0)); then
    unformatted="$(gofmt -l "${go_files[@]}")"
    if [[ -n "$unformatted" ]]; then
        printf 'Go files need gofmt:\n%s\n' "$unformatted" >&2
        exit 1
    fi
fi

echo "== Module integrity =="
go mod verify

echo "== Static analysis =="
go vet ./...

echo "== Race-enabled tests =="
go test -race -coverprofile=dist/coverage.out ./...

echo "== Vulnerability analysis =="
go run golang.org/x/vuln/cmd/govulncheck@v1.2.0 ./...

echo "Analysis and security checks passed."
