# Project direction and beta architecture

> Status: current implementation direction. This document distinguishes implemented behavior from the remaining beta work.

## Goal

updater3000 is a standalone client-side updater executable launched by applications. It is not a hosted updater service and does not require applications to register with a central service.

The core owns update trust, artifact verification, staging, and installation. The host owns product identity, UI, update policy, and the trusted initial root.

## Architecture decision

The active core is Go, using the maintained `github.com/theupdateframework/go-tuf/v2` client for update metadata and key lifecycle. A small JSON request file is the integration boundary for applications on every supported platform. The Go package remains available to Go applications.

```
Host application
  ├── product identity, channel, UI, restart policy
  └── updater3000 executable + JSON request
        ├── TUF metadata refresh and root rotation
        ├── target selection and authenticated download
        ├── safe staging and file replacement
        ├── single-file transaction recovery
        └── release-source integration (planned)
```

Lua is no longer required for the update path. Application-specific behavior belongs in the host API; it must not be able to bypass verification or filesystem policy. The executable accepts a bounded JSON request file. TUF's signed repository metadata is separate JSON defined by the TUF protocol.

## Trust and signing

TUF is the update trust protocol. Do not create a parallel sidecar-signature scheme. See the [threat model](threat-model.md), [protocol evaluation](protocol-evaluation.md), and [key lifecycle](trust-and-key-lifecycle.md) for the supporting decisions.

- The host provisions an initial trusted root through a trusted installation channel.
- Root metadata controls authorized signing keys and thresholds.
- Targets metadata authenticates artifact paths, lengths, and hashes.
- Snapshot and timestamp metadata provide consistency and freshness checks.
- Routine release keys remain separate from offline root authority.
- Key rotation, loss, revocation, and catastrophic root recovery are described in [trust and key lifecycle](trust-and-key-lifecycle.md).

Losing an online Targets key can be handled by an authorized root update. Losing enough root keys to satisfy the current threshold cannot be repaired in-band; the product needs a separately provisioned recovery path before release.

A valid entitlement or successful HTTPS request is not proof that an artifact is authentic. Provider and entitlement checks remain separate from TUF verification.

## Responsibilities

### Host application

- Supply product identity, current version, channel, trusted initial root, and installation root.
- Decide when updates are checked and whether the user is prompted.
- Own UI, progress presentation, restart timing, and application-specific migration.
- Keep entitlement credentials and other application secrets outside public update metadata.
- Use the package manager when the installation is package-manager-owned.

### updater3000

- Refresh and validate TUF metadata.
- Enforce metadata signatures, thresholds, expiry, and rollback/freeze protections provided by TUF.
- Resolve a named target and enforce a configured maximum target size.
- Download and authenticate target bytes before changing the live installation.
- Validate relative destination paths and prevent filesystem escapes.
- Stage and replace a single file inside an application-owned installation root.
- Return clear process exit codes and error messages through the executable; retain the Go API for Go callers.

A release source may locate metadata and artifacts, but it cannot declare arbitrary bytes trusted. The core's trust policy remains authoritative.

## Release sources and installation modes

Keep release discovery separate from installation.

Potential release sources include GitHub Releases, Gumroad downloads, and generic HTTPS repositories. These are not yet complete provider adapters. Each source must resolve to a TUF repository or authenticated target metadata; a provider's own checksum or license response is not a replacement for TUF.

Installation modes are separate:

- **Application-owned directory:** current initial target for safe single-file replacement.
- **Portable archive or multi-file application:** archive extraction and transaction support are still required.
- **Windows locked executable/DLL:** the Windows helper waits for the host process to exit, verifies the staged digest, and applies the journaled replacement. End-to-end tests against genuinely locked executables and loaded DLLs are still required.
- **Linux/macOS executable or shared library:** single-file staged replacement is implemented, but callers must close the application before replacing a running file.
- **Package-manager-owned installation:** not implemented; updater3000 must delegate rather than overwrite manager-owned files.
- **Installer-based deployments:** not implemented.

Do not claim universal atomicity or rollback. Publish a compatibility matrix only after each provider/platform/install-mode combination has a test and documented guarantee.

## Current implementation

The Go package currently provides:

- TUF client initialization from a host-provisioned root.
- HTTPS-only repository URLs and HTTPS-only redirects.
- A 30-second default request timeout and a configurable 512 MiB default target limit.
- Metadata and target caching.
- A one-refresh-per-client lifecycle.
- Verified target retrieval.
- Journaled, staged replacement of one file beneath an existing application-owned root, using Go's `os.Root` APIs to prevent path traversal and symlink escapes.
- Recovery of interrupted single-file replacements on the next install.
- A Windows self-helper mode in the same updater executable for applying a verified staged target after the host process exits.
- A standalone CLI for target selection and verified installation, plus the Go API.
- Jenkins runs Linux analysis/tests and CGO-free executable builds, native macOS tests and executable builds, and native Windows tests and executable builds.

Current limitations:

- The target is buffered in memory and capped; large archive streaming is not implemented.
- There is no multi-file transaction journal or rollback across a group of files. Single-file recovery is implemented; power-loss durability still depends on platform/filesystem semantics.
- The Windows helper test currently exercises a genuinely locked executable file; an end-to-end test with a loaded DLL is still needed before claiming full locked-file coverage.
- No archive extraction, provider adapters, package-manager detection, or entitlement integration is implemented.
- The CLI currently runs synchronously and does not expose progress callbacks or cancellation.
- TUF integration tests cover root rotation, valid installation, tampered-target rejection, expired timestamp rejection, malformed signed custom metadata, and mismatches for product, channel, version, platform, and architecture. Rollback/freeze, delegated-role, and insufficient-threshold scenarios still need coverage. Single-file recovery is covered separately by deterministic transaction tests.
- The original C/Lua prototype is obsolete and should not be treated as a supported implementation.

## Beta exit criteria

A beta should not be cut until all of the following are true:

1. **Trust integration tests:** deterministic TUF repository fixtures cover valid updates, tampered targets, expired metadata, rollback attempts, root rotation, delegated signing, and insufficient signatures.
2. **Installation recovery:** deterministic tests cover every journal transition; interrupted single-file installs recover to the old or new complete file, never a partial payload. Multi-file rollback remains out of beta scope.
3. **Windows handoff:** integration tests hold an executable and a loaded DLL open, verify the direct update fails safely, then verify the helper replaces them after the host exits.
4. **Cross-platform ABI:** Windows DLL, Linux SO, and macOS dylib builds are tested with a small C host that exercises create, refresh, install failure, error retrieval, and destroy.
5. **Install-mode boundaries:** package-manager-owned files are detected or explicitly refused; app-owned paths remain confined to the declared root.
6. **Release packaging:** reproducible artifacts, checksums, release notes, and ABI/version policy are in place.
7. **License and notices:** Apache-2.0 is in place; keep third-party notices accurate as dependencies and bundled code change.

## Relationship to Fe

Fe is the first reference integration, not a special case inside the core. Fe supplies its product identity, channel, root, and installation context, then calls updater3000. The same executable request format must work for unrelated applications without a hosted updater service.

## Non-goals

- A central service every application must register with.
- Shipping signing private keys in clients or build artifacts.
- Trusting a new root solely because it arrived over HTTPS.
- Letting provider code or scripts bypass TUF verification.
- Silently replacing package-manager-owned files.
- Promising universal rollback or atomicity without platform-specific tests.
