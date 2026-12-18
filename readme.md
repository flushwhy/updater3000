# updater3000

updater3000 is a standalone, cross-platform updater executable written in Go. Applications launch it with a JSON request; updater3000 owns TUF verification, downloading, staging, installation, and recovery.

It is not a hosted update service. The application ships the matching updater executable and provisions its trusted TUF root through a trusted installation channel.

## What it does

- Verifies repository metadata and target artifacts with [The Update Framework (TUF)](https://theupdateframework.io/) using go-tuf.
- Requires HTTPS repository URLs and HTTPS-only redirects.
- Bounds requests and target downloads (512 MiB default).
- Persists TUF metadata and verified-target caches in a private state directory.
- Selects targets by exact product, channel, version, platform, and architecture metadata.
- Installs one verified file using rooted filesystem operations, staging, a transaction journal, and recovery.
- On Windows, can wait for the host application to exit and replace its locked executable using the same updater executable in internal helper mode.

No C ABI, shared library, C compiler, or separate helper binary is required.

## Use it

Ship `updater3000.exe` on Windows, `updater3000` on Linux, or `updater3000` on macOS alongside your application. Create a request JSON file and launch:

```sh
updater3000 install --config update-request.json
```

Example request:

```json
{
  "metadata_url": "https://updates.example.com/metadata",
  "targets_url": "https://updates.example.com/targets",
  "trusted_root": "trusted-root.json",
  "state_dir": "update-state",
  "target_query": {
    "product": "my-app",
    "channel": "stable",
    "version": "1.2.3",
    "platform": "windows",
    "architecture": "amd64"
  },
  "install_root": ".",
  "destination": "MyApp.exe"
}
```

Paths for `trusted_root`, `state_dir`, and `install_root` are resolved relative to the request file. The request must contain exactly one of `target_name` or `target_query`. Use `target_name` when the host already knows the signed TUF target path; use `target_query` to select an exact match from signed top-level target custom metadata.

The trusted root is public trust configuration, not a secret. Provision it with the application; never download an initial root and trust it on first use. Protect the request, trusted root, state directory, and installation directory with appropriate OS permissions.

### Windows updates to a running application

The host launches updater3000 and supplies its own process ID:

```json
{
  "metadata_url": "https://updates.example.com/metadata",
  "trusted_root": "trusted-root.json",
  "state_dir": "update-state",
  "target_name": "windows/amd64/MyApp.exe",
  "install_root": ".",
  "destination": "MyApp.exe",
  "install_after_exit": true,
  "wait_pid": 1234
}
```

updater3000 verifies and stages the target, then starts a second instance of itself in private helper mode. That helper waits for the host process handle (derived from `wait_pid`), rechecks the staged SHA-256 digest, and performs the journaled replacement. The host should launch updater3000 and then exit. The helper does not automatically restart the application.

On Linux and macOS, close the application before asking updater3000 to replace its executable. `install_after_exit` is currently Windows-only.

## Go API

The Go package remains available to Go applications:

```go
package main

import (
    "log"
    "os"

    updater "github.com/flushwhy/updater3000"
)

func main() {
    root, err := os.ReadFile("trusted-root.json")
    if err != nil {
        log.Fatal(err)
    }

    client, err := updater.New(updater.Config{
        MetadataURL: "https://updates.example.com/metadata",
        TrustedRoot: root,
        StateDir:    "./update-state",
    })
    if err != nil {
        log.Fatal(err)
    }

    if err := client.InstallTarget(
        "windows/amd64/MyApp.exe",
        "./my-app",
        "MyApp.exe",
    ); err != nil {
        log.Fatal(err)
    }
}
```

A client instance performs one metadata refresh. Create a new client for a later update check, using the application's provisioned initial root and the same private state directory.

Only one updater may install a given destination at a time. Each install takes an OS-level lock in `state_dir/locks`; concurrent attempts fail with `install already in progress for destination` instead of risking an ambiguous journal. If an ambiguous journal still occurs, the error names the exact journal file to inspect and remove. On Windows, `state_dir` also receives an owner-only DACL; ACL failures fail closed rather than leaving a shared state directory.

## Build and test

Requires Go 1.25.0. No C toolchain or CGO is needed.

```sh
go test ./...
go vet ./...
go build -trimpath -o dist/updater3000 ./cmd/updater3000
```

`updater3000 version` prints the embedded build version (`dev` unless injected with `-ldflags "-X main.version=<version>"`).

GitHub Actions is the CI system of record. Pull requests run Linux quality analysis and race-enabled tests, plus native tests and executable builds on Windows, Linux, and macOS with `CGO_ENABLED=0`. Scheduled security workflows run govulncheck, gitleaks, and CodeQL. See [docs/ci/github-actions.md](docs/ci/github-actions.md).

## Release downloads

Stable releases publish standalone executables for Linux, macOS, Windows, FreeBSD, OpenBSD, NetBSD, DragonFly BSD, and illumos. Linux amd64 and arm64 releases also include native `.deb`, `.rpm`, `.apk`, and Arch Linux `.pkg.tar.zst` packages.

Every release includes `SHA256SUMS` and a machine-readable `manifest.json`. See [docs/releases.md](docs/releases.md) for the full platform matrix, package installation examples, and support/testing notes.

## Current boundaries

- Installation replaces one file at a time. Archive extraction and multi-file transactions are not implemented.
- Package-manager-owned installations must be updated by their package manager.
- Windows process handoff is supported by the self-contained helper mode. Linux/macOS callers must close the application before replacing a running executable.
- The updater does not automatically restart the application.
- TUF metadata and artifact verification remain mandatory; HTTPS or provider checksums alone are not trusted.

## License

Apache-2.0. See [LICENSE](LICENSE) and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
