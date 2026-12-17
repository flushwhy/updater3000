# Release assets

Stable tags use the form `vMAJOR.MINOR.PATCH`. Pushing a tag starts the release workflow.

## Standalone executables

The release workflow cross-compiles the CLI with `CGO_ENABLED=0` and publishes standalone executables for:

| Operating system | Architectures |
| --- | --- |
| Linux | amd64, arm64, armv7, riscv64, ppc64le, s390x, loong64 |
| macOS | amd64, arm64 |
| Windows | amd64, arm64, 386 |
| FreeBSD | amd64, arm64, armv7 |
| OpenBSD | amd64, arm64 |
| NetBSD | amd64, arm64 |
| DragonFly BSD | amd64 |
| illumos | amd64 |

The BSD and illumos assets are cross-compiled. A successful cross-build is not a claim that every target has received native runtime testing. Native CI currently exercises Linux, macOS, and Windows.

## Linux packages

For Linux amd64 and arm64, each release also includes:

- Debian and Ubuntu: `.deb`
- Fedora, RHEL, Rocky, AlmaLinux, and openSUSE: `.rpm`
- Alpine Linux: `.apk`
- Arch Linux: `.pkg.tar.zst`

These packages install the standalone executable at `/usr/bin/updater3000` and install the Apache-2.0 license in the system documentation directory. They do not install a service or modify system configuration.

The packages are generated from one configuration using the pinned [nFPM](https://github.com/goreleaser/nfpm) packager. The Alpine package contains the same CGO-disabled Go executable; package format alone does not guarantee compatibility with every Alpine release or architecture. The initial package matrix is limited to amd64 and arm64.

Examples:

```sh
# Debian / Ubuntu
sudo apt install ./updater3000_1.0.0_amd64.deb

# Fedora / RHEL family
sudo dnf install ./updater3000-1.0.0-1.x86_64.rpm

# Alpine
sudo apk add --allow-untrusted ./updater3000-1.0.0-r0.apk

# Arch Linux
sudo pacman -U ./updater3000-1.0.0-1-x86_64.pkg.tar.zst
```

Package managers own package-installed files. Do not use updater3000's single-file installer to replace its own package-managed executable; update it through the system package manager.

## Integrity

Every release includes:

- `SHA256SUMS` for all executable and package assets.
- `manifest.json` with each asset's filename, size, and SHA-256 digest.

The TUF verification performed by updater3000 is separate from release-asset checksums. Checksums help verify downloaded release files; they do not replace trusted TUF metadata when updating application payloads.
