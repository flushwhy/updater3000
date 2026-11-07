# updater3000

updater3000 is a reusable client-side update library. It is designed to be embedded by applications rather than operated as a hosted update service.

The project is moving from its original Windows-only C/Lua prototype to a Go core built on [The Update Framework (TUF)](https://theupdateframework.io/). TUF handles authenticated update metadata, root rotation, delegated signing roles, metadata expiry, and target verification. updater3000 will own the application-facing update lifecycle and safe installation.

## Current implementation

The Go package currently provides:

- A TUF client initialized from a trusted root supplied by the host application.
- HTTPS-only metadata and target repositories.
- Authenticated target length/hash verification through go-tuf, with a configurable 512 MiB default target limit.
- A private local metadata and verified-target cache.
- Explicit errors for invalid repository URLs and unsafe target names.

It does **not** install files yet. Downloaded targets are verified and cached; a later layer will stage and apply them safely. The existing C/Lua DLL is a prototype and is not the new core.

## Go API

```go
package main

import (
    "log"
    "os"

    "github.com/flushwhy/updater3000"
)

func main() {
    root, err := os.ReadFile("trusted-root.json")
    if err != nil {
        log.Fatal(err)
    }

    client, err := updater.New(updater.Config{
        MetadataURL: "https://updates.example.com/metadata",
        TargetsURL:  "https://updates.example.com/targets",
        TrustedRoot: root,
        StateDir:    "./update-state",
    })
    if err != nil {
        log.Fatal(err)
    }

    if err := client.Refresh(); err != nil {
        log.Fatal(err)
    }

    artifact, err := client.DownloadTarget("windows/x86_64/my-app.zip")
    if err != nil {
        log.Fatal(err)
    }
    _ = artifact // verified bytes; installation is intentionally separate
}
```

The initial root is a trust anchor. Provision it with the application through a trusted installation channel. Do not download an initial root and trust it on first use.

A client instance performs one metadata refresh. Create a new client for a later update check, using the application's provisioned initial root and the same private state directory.

## Build and test

Requires Go 1.25 or newer.

```sh
go test ./...
go vet ./...
```

The Go core is tested on Windows, Linux, and macOS in GitHub Actions. The legacy C/Lua prototype still uses xmake and LuaJIT; it is not part of the Go core test suite.

## Planned beta scope

1. TUF-backed update discovery and verified artifact retrieval.
2. Stable C ABI for embedding the core from C, C++, Odin, and other FFI-capable languages.
3. Safe staging and replacement of executables and shared libraries in application-owned install roots.
4. Interrupted-update recovery and a documented Windows locked-file handoff.
5. A small reference host and a repeatable TUF repository fixture.
6. Release packaging and a tested platform/install-mode support matrix.

Package-manager-owned installations will delegate to their package manager rather than overwrite managed files. GitHub Releases, Gumroad, and generic HTTPS are release sources; none of them replaces TUF's artifact trust checks.
