# GitHub Actions CI and release policy

GitHub Actions is the CI system of record for updater3000. Workflows run on GitHub-hosted runners, so there are no agents to provision or maintain; the Go toolchain is installed per run from `go.mod` via `actions/setup-go`.

## Workflows

| Workflow | File | Responsibility |
| --- | --- | --- |
| CI | `.github/workflows/ci.yml` | Quality analysis on Linux (module tidy and integrity, gofmt, `go vet`, race-enabled tests) plus native tests, `go vet`, and CGO-free executable builds on Linux, macOS, and Windows, with the built executable uploaded as an artifact. |
| Security | `.github/workflows/security.yml` | govulncheck dependency and reachable-vulnerability scanning, gitleaks secret scanning over Git history, and CodeQL static analysis. Runs on pull requests, pushes to `main`, and a weekly schedule. |

Release Please (`.github/workflows/release-please.yml`) owns version calculation, changelogs, Git tags, and GitHub Releases.

## Conventions

- All action references are pinned to commit SHAs; bump them deliberately.
- Executable builds use `CGO_ENABLED=0`, `-trimpath`, and `-ldflags="-s -w"`.
- The `--help` smoke check asserts the CLI exits with status 2 (usage); keep the exit-code contract stable or update the check knowingly.
- `go mod tidy -diff` must stay clean; the module graph is part of the build contract.
- Treat PR workflows as untrusted: they run with least-privilege `contents: read` permissions and hold no secrets. Release credentials, if introduced later, must never be exposed to pull-request workflows.

## Merging and releases

1. Open a PR and wait for the CI and Security checks plus review.
2. Merge to `main`; release-please opens a release PR.
3. Merging the release PR creates the tag and GitHub Release.
4. Publish binaries only after tagged source passes full platform builds; artifact publication from tags is a separate step and is not yet configured.

A GitHub Release alone is not proof that binaries passed CI.
