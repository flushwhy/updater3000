# Project direction and update architecture

> Status: design direction, not an implementation guarantee. This document records the intended scope for the next major evolution of updater3000.

## Goal

Turn updater3000 into a reusable, opinionated update library that applications embed and call directly. It should retain its identity as a client-side updater, while taking responsibility for the security-critical and failure-prone parts of updating.

**This is not a hosted updater service.** An application does not need to be registered with updater3000, added to a central service, or depend on a permanently running updater daemon. Fe should be able to link or bundle the updater library and configure its own release source. Other applications should be able to do the same.

The intended shape is:

```
Application (Fe, desktop app, game, utility, etc.)
  └── updater3000 library (linked or bundled)
        ├── update policy and version selection
        ├── release metadata validation
        ├── download and integrity verification
        ├── safe staging and installation handoff
        ├── recovery / rollback where supported
        └── deployment provider adapters
              ├── GitHub Releases
              ├── Gumroad
              └── generic HTTPS / custom feeds
```

The application supplies identity, current version, target installation context, trusted update configuration, and optional callbacks/UI. updater3000 performs the update workflow. The library must not require an app-specific updater service.

## Product principles

1. **Library first, not service first.** Ship a documented library/API that an application can embed. A small helper process may be used for platform-specific replacement or restart operations, but it is an implementation detail—not a central service requirement.
2. **Opinionated defaults.** Make the safe path the easy path. Validate metadata, select compatible assets, verify authenticity, stage before applying, and fail closed. Avoid making every host application reimplement update policy.
3. **Provider-neutral core.** GitHub, Gumroad, and custom deployment sources are providers, not separate update engines. Providers locate releases and may establish entitlement; the core validates the signed release and applies it.
4. **Deployment-aware installation.** The updater must understand that a self-contained archive, a Gumroad download, a GitHub release asset, and a package-manager installation have different delivery and installation rules. Never overwrite files owned by a system package manager.
5. **No unsafe scripting as the update authority.** Host-provided scripts must not control cryptographic verification or bypass the core's safety checks. Prefer a narrow, typed configuration and API over an embedded general-purpose scripting runtime for security-critical decisions.
6. **Recoverable operations.** Interrupted downloads or installs must not leave the application half-updated. Stage first, keep enough state to recover, and use atomic replacement or a platform-appropriate handoff wherever possible.
7. **Documented and testable behavior.** Every supported OS, architecture, deployment type, and install mode must have explicit guarantees and tests. Do not claim universal atomicity or rollback where the platform cannot provide it.

## Responsibilities and boundary

### The host application owns

- Its product/application identifier, current version, and release channel.
- Its trusted updater configuration and public-key trust roots.
- User-facing update prompts, progress display, and application-specific restart behavior.
- Declaring its installation mode and any application-specific data migration hooks.
- Deciding whether updates are automatic, prompted, or disabled.

### updater3000 owns

- Fetching and validating release metadata.
- Version and channel policy, including minimum supported updater version.
- Selecting an asset compatible with the current OS, architecture, ABI, and install mode.
- Downloading with bounded resource use and correct HTTP error handling.
- Authenticating release metadata and verifying downloaded bytes against authenticated hashes.
- Safe staging, installation handoff, recovery state, and supported rollback behavior.
- Enforcing downgrade / rollback policy and refusing incompatible or untrusted updates.
- A stable, documented API and provider interface.

A provider must not be able to mark an arbitrary downloaded file as trusted. Provider results are inputs to the core; the core's trust policy remains authoritative.

## Release and deployment model

Separate **where a release is found** from **how it is installed**.

### Release providers

A provider resolves a product, channel, and version into release metadata and asset locations. Initial candidates:

- **GitHub Releases:** public or authenticated release metadata and assets.
- **Gumroad:** product/license entitlement and the appropriate customer download. Gumroad is a distribution/entitlement integration, not the update engine.
- **Generic HTTPS feed:** a documented feed format for self-hosted or other deployment systems.

The provider interface should be small enough that adding a source does not duplicate version selection, signature verification, staging, or installation logic.

### Installation modes

Installation is a separate concern from release hosting. Design explicit strategies for:

- App-owned directory / portable archive installs.
- App-owned bundle or directory installs on desktop platforms.
- Platform-specific installer packages, when the updater is explicitly allowed to invoke them.
- Package-manager-owned installs (Homebrew, APT, RPM/DNF, Chocolatey, WinGet, and similar).

For package-manager-owned installations, updater3000 should normally detect and report the owning manager and direct the user or host app to that manager's supported update operation. It must not silently replace package-managed files behind the manager's back. Support for a package manager is only real once the corresponding package feed and installation behavior are documented and tested.

A release provider does not imply that every installation mode is supported. The compatibility matrix must state which provider + platform + installation combinations are supported.

## Security requirements

These are design requirements for implementation, not claims about the current code.

- Authenticate update metadata using a standard, reviewed signing format and algorithm. Do not treat TLS or a checksum downloaded beside an asset as a substitute for signed metadata.
- The signed metadata must bind the product, channel, version, target platform, asset URL or identity, asset size, and cryptographic digest.
- Embed or securely provision public trust roots in the application/library. Never ship signing private keys in clients.
- Define key identifiers, rotation, revocation/recovery, and minimum updater-version policy before shipping a stable protocol.
- Enforce HTTPS certificate validation, bounded redirects, timeouts, maximum download sizes, and HTTP status checks.
- Reject malformed metadata, incompatible assets, unexpected product IDs, hash/signature mismatches, and prohibited downgrades.
- Stage downloads away from the live installation. Verify before any executable content is launched or installed.
- Use restrictive filesystem permissions and defend against path traversal, symlink/reparse-point attacks, and time-of-check/time-of-use races.
- Persist enough transaction state to recover after process termination or power loss.
- Treat entitlement and artifact authenticity as separate checks. A valid Gumroad license is not, by itself, proof that an arbitrary file is safe to execute.
- Provide an explicit offline policy. Do not make every application launch depend on a live license or release-server request unless the host deliberately chooses that behavior.

Evaluate established update-security specifications and libraries (especially The Update Framework / TUF) before inventing a custom metadata protocol. If a custom format is justified, document its canonical encoding, signature coverage, version semantics, key rotation, expiry, and rollback/freeze protections.

## API direction

The target is a small, stable C-compatible ABI so applications written in C, C++, Go, Rust, and other languages with FFI support can embed it. The implementation language is still an open design decision; the public ABI should not force host applications to share that language.

The API should be explicit and structured rather than a single opaque `updater_init(config.lua)` call. Conceptual operations include:

- Create an updater context from validated configuration.
- Check for an update and return a structured result.
- Download and verify a selected release into staging.
- Apply or schedule the staged update using the selected installation strategy.
- Query progress and structured errors.
- Recover or inspect an interrupted update transaction.

The exact API, ABI versioning, memory ownership rules, threading model, cancellation semantics, and callback contract must be specified before implementation. Avoid exposing arbitrary filesystem or process execution primitives to provider code.

## Compatibility and deployment matrix

Do not promise “works with any deployment” as an unqualified claim. Build and publish a matrix covering at least:

| Dimension | Values to evaluate |
|---|---|
| Operating system | Windows, Linux, macOS |
| Architecture | x86-64, ARM64; others only with tested builds |
| Release source | GitHub Releases, Gumroad, generic HTTPS feed |
| Install mode | Portable/app-owned directory, platform bundle, installer, package manager |
| Update action | In-place, helper-process handoff, installer invocation, package-manager delegation |
| Recovery | Atomic switch, backup/restore, retry-only, unsupported |

Each cell must be marked supported, unsupported, or not yet tested, with the limitations explained. A platform-specific helper is acceptable where required; a permanent central updater service is not a prerequisite.

## Relationship to Fe

Fe should be the first reference integration, not a special case baked into the updater core.

- Fe links or bundles updater3000 and calls its API.
- Fe provides its product identity, release channel, trusted configuration, and installation context.
- updater3000 handles update discovery, verification, staging, and the supported apply path.
- Fe must not need to register with a hosted updater service.
- If Fe is installed through a package manager, Fe should delegate to that manager rather than bypassing it.
- The same library should be reusable by unrelated applications with their own provider configuration and trust roots.

This keeps Fe's update UX in Fe while centralizing the difficult, security-sensitive mechanics in a reusable library.

## Current prototype: gaps to address

The current repository is a Windows-oriented C DLL prototype with LuaJIT-driven update logic. It is a useful starting point, but it does not yet meet the requirements above.

Known gaps to resolve before calling it safe or production-ready:

- The sample `config.lua` mixes xmake build DSL with runtime Lua and is not a valid standalone runtime configuration.
- The downloader must reject HTTP error status codes, enforce size limits, and use robust temporary-file handling.
- Downloads need safe staging and atomic finalization; current download success is not an installation transaction.
- There is no complete apply/install strategy, rollback, interrupted-update recovery, or downgrade protection.
- The Lua sandbox needs a security review. A general-purpose script runtime should not own trust decisions or be treated as a security boundary without strong evidence.
- The test harness is Windows-specific and depends on external network behavior; core tests should be deterministic and run in CI.
- The current build and public API are Windows DLL-oriented; cross-platform library packaging and ABI compatibility are not yet defined.
- The repository has no license file. Choose and add a project license before presenting it as a reusable public dependency.

## Suggested implementation sequence

1. **Decisions and threat model:** supported OS/architectures, C ABI and implementation-language choice, license, install modes, trust model, and threat model.
2. **Protocol foundation:** choose/evaluate TUF or another established signed-metadata approach; specify product/channel/version/target metadata and key lifecycle.
3. **Core library:** stable C ABI, provider interface, version/asset selection, bounded download, authenticated verification, and structured errors.
4. **Safe installation:** staging, platform-specific helper/handoff, transaction journal, recovery, and rollback where supportable.
5. **Providers:** GitHub Releases, generic HTTPS, then Gumroad entitlement/download integration.
6. **Reference integrations:** Fe first, followed by a small sample host app demonstrating reuse from another language.
7. **Release quality:** cross-platform CI, hermetic security/failure tests, documented compatibility matrix, API/ABI stability policy, and signed updater releases.

## Non-goals

- A central hosted service that every application must register with.
- Requiring Fe or other applications to become part of an updater3000 ecosystem to receive updates.
- Letting a provider or downloaded script bypass signature verification.
- Silently replacing package-manager-owned files.
- Claiming universal rollback or atomic installation without platform-specific implementation and tests.
