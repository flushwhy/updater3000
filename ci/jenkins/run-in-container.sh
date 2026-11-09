#!/usr/bin/env bash
set -euo pipefail

if (($# == 0)); then
    echo "Usage: $0 command [args...]" >&2
    exit 2
fi

if command -v podman >/dev/null 2>&1; then
    runtime=podman
    pull_policy=never
    volume="$PWD:/workspace:Z"
elif command -v docker >/dev/null 2>&1; then
    runtime=docker
    pull_policy=false
    volume="$PWD:/workspace"
else
    echo "A Podman or Docker runtime is required on this Jenkins agent." >&2
    exit 127
fi

image=updater3000-ci:go1.25.0
"$runtime" build --pull="$pull_policy" --tag "$image" --file ci/jenkins/Dockerfile .

mkdir -p dist
exec "$runtime" run --rm \
    --user "$(id -u):$(id -g)" \
    --volume "$volume" \
    --workdir /workspace \
    --env HOME=/tmp/home \
    --env GOPATH=/tmp/go \
    --env GOCACHE=/tmp/go-cache \
    --env GOMODCACHE=/tmp/go-mod \
    "$image" "$@"
