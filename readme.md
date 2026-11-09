# updater3000

updater3000 is a reusable client-side update library. It is designed to be embedded by applications rather than operated as a hosted update service.

The core is written in Go and uses [The Update Framework (TUF)](https://theupdateframework.io/) for authenticated update metadata, root rotation, delegated signing roles, metadata expiry, and target verification. A C ABI exposes the same core to C, C++, Odin, and other FFI-capable hosts.

## Current implementation

- TUF client initialized from a trusted root supplied by the host application.
- HTTPS-only metadata and target repositories, bounded requests, and HTTPS-only redirects.
- Authenticated target length/hash verification through go-tuf, with a configurable 512 MiB default target limit.
- Local metadata and verified-target caches (0700 directory permissions on POSIX).
- Safe installation into an application-owned directory using Go's traversal-resistant `os.Root` filesystem APIs.
- Journaled single-file replacement with a same-directory backup and recovery on the next install after interruption.
- Existing regular-file permissions are preserved; new files default to mode 0755.
- Windows helper executable for replacing a running executable or loaded DLL after the host process exits.
- Unsafe relative paths, reserved Windows names, symlink escapes, non-regular destinations, and empty payloads are rejected.
- Signed target selection by product, channel, exact version, platform, and architecture through the Go API and C ABI.

The installation operation replaces one verified target file. Windows locked-file updates use the separately packaged helper; the helper waits for the host process to exit and then applies the staged update. It does not automatically restart the application. Archive extraction and package-manager-owned installations remain out of scope.

The original C/Lua DLL is a prototype and is no longer the active implementation.

## Go API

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

    if err := client.InstallTarget(
        "windows/x86_64/my-app.exe",
        "./my-app",
        "my-app.exe",
    ); err != nil {
        log.Fatal(err)
    }
}
```

The initial root is a trust anchor. Provision it with the application through a trusted installation channel. Do not download an initial root and trust it on first use.

A client instance performs one metadata refresh. Create a new client for a later update check, using the application's provisioned initial root and the same private state directory.

## Signed target selection

Target selection uses the authenticated `custom` object on top-level TUF targets. Each releasable artifact should include:

```json
{
  "custom": {
    "product": "my-app",
    "channel": "stable",
    "version": "1.2.3",
    "platform": "windows",
    "architecture": "amd64"
  }
}
```

The Go API's `FindTarget` and C ABI's `updater_find_target` require an exact match for all five fields. A missing or duplicate match is an error; the caller must not guess between artifacts. The returned target name is still passed to `InstallTarget`, which downloads and verifies its bytes through TUF before replacing anything.

This first version deliberately selects an exact version rather than guessing which version is newest. Release ordering and update policy remain the host application's decision.

## C ABI

Include [`include/updater3000.h`](include/updater3000.h). The API uses an opaque 64-bit handle:

```c
updater_handle handle = updater_create(
    "https://updates.example.com/metadata",
    NULL,
    "trusted-root.json",
    "update-state"
);

if (handle == 0) {
    char *error = updater_last_error(0);
    /* report error */
    updater_free_string(error);
    return 1;
}

if (!updater_install_target(
        handle,
        "windows/x86_64/my-app.exe",
        ".",
        "MyApp.exe")) {
    char *error = updater_last_error(handle);
    /* report error */
    updater_free_string(error);
}

updater_destroy(handle);
```

- `updater_create` returns zero on failure. A null targets URL defaults to `<metadata-url>/targets`.
- `updater_refresh` refreshes TUF metadata. Installation also refreshes automatically if needed.
- `updater_install_target` takes a TUF target name, an existing installation root, and a slash-separated relative destination.
- `updater_find_target` returns an allocated target name for an exact signed product/channel/version/platform/architecture match; release it with `updater_free_string` and pass it to `updater_install_target`.
- Windows: `updater_install_target_after_exit` stages the verified target and starts the separately packaged `updater3000-helper.exe`. The helper waits for the current process to exit, rechecks the staged bytes against the digest passed by the updater, then performs the journaled replacement. It returns when the helper starts, not when installation finishes. Other platforms return an unsupported-operation error.
- `updater_last_error` returns allocated memory. Release it with `updater_free_string`.
- `updater_last_error_code` returns an `updater_error_code` value (`INVALID_ARGUMENT`, `IO`, `INITIALIZATION`, `INVALID_HANDLE`, `METADATA`, or `INSTALL`). The message string retains the detailed cause.
- `updater_destroy` releases the context.

Calls on the same handle are serialized. `updater_install_target_after_exit` returns once the helper starts; the replacement completes after the host process exits.

## C reference host

`tools/reference_host.c` is a small cross-platform example that loads the shared library dynamically, selects an exact signed target, and installs it. It accepts an optional helper path for Windows locked-file replacement.

```sh
updater3000-reference-host <library> <metadata-url> <targets-url|-> <trusted-root> <state-dir> <product> <channel> <version> <platform> <architecture> <install-root> <destination> [helper-path]
```

The host is currently built by Jenkins on Linux and macOS. The Windows Jenkins stage runs the Go tests but does not yet build or exercise the Windows C ABI. Supply a real TUF repository and a trusted root provisioned by your application; the example does not create signing keys or weaken trust checks.

## Build and test

Requires Go 1.25 or newer. Building the C shared library also requires a C compiler (MinGW-w64 GCC on Windows).

```sh
go test ./...
go vet ./...
```

Build the shared library for the current platform:

```sh
# Windows
go build -buildmode=c-shared -o dist/updater3000.dll ./cmd/updater3000

# Linux
go build -buildmode=c-shared -o dist/libupdater3000.so ./cmd/updater3000

# macOS
go build -buildmode=c-shared -o dist/libupdater3000.dylib ./cmd/updater3000
```

Jenkins is the CI system of record. Pull requests run Linux analysis and shared-library builds, macOS shared-library builds, and native Windows Go tests. The Windows DLL and C reference host are not yet built by Jenkins.

## Remaining beta scope

1. End-to-end Windows tests with an executable and DLL genuinely locked by a running process.
2. A small C reference host that exercises the ABI against a local TUF repository.
3. Windows DLL/C-host validation, a C ABI smoke test on every platform, release packaging, API/ABI stability policy, and a tested platform/install-mode support matrix.

Package-manager-owned installations will delegate to their package manager rather than overwrite managed files. GitHub Releases, Gumroad, and generic HTTPS are release sources; none of them replaces TUF's artifact trust checks.

## License

The updater3000 project is licensed under the Apache License 2.0. See
[`LICENSE`](LICENSE) for the full text. Third-party components retain their
own licenses; see [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).
