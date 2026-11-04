# updater3000 threat model

> Status: initial design artifact. This document defines security goals and trust boundaries for the planned library; it does not claim that the current prototype satisfies them.

## Scope

updater3000 is an embedded, client-side update library. It receives release information, downloads artifacts, verifies their authenticity, stages them, and coordinates an installation strategy selected for the host application's deployment.

The host application remains responsible for its UI, update consent/policy, product identity, trusted key configuration, and application-specific migration or restart behavior. updater3000 is responsible for enforcing the update protocol and installation safety rules.

This threat model covers the update path from release discovery through installation handoff. It does not attempt to threat-model the host application's ordinary runtime or the security of the release provider's entire platform.

## Assets to protect

- **Installed application:** executable files and application-owned installation state.
- **Update artifacts:** downloaded packages and the exact bytes that may be installed.
- **Trust configuration:** trusted signing keys, key identifiers, and key lifecycle state.
- **Release policy:** product identity, channel, version ordering, target platform, and downgrade policy.
- **Transaction state:** staging data, backups, and recovery records.
- **Host configuration:** installation mode and provider configuration supplied by the application.
- **User data:** files that an update must not overwrite, delete, or expose.

## Trust boundaries

1. **Host application → updater core:** configuration is untrusted until validated. The host may choose policy, but it must not be able to disable mandatory artifact-authentication checks accidentally.
2. **Updater core → release provider:** provider responses are untrusted discovery data. A provider may locate a release or establish entitlement; it cannot independently declare artifact bytes authentic.
3. **Network → downloader:** all remote content is attacker-controlled until authenticated. TLS protects transport but does not replace signed release metadata.
4. **Metadata → artifact:** authenticated metadata must bind the product, channel, version, target, asset identity/location, size, and digest to the artifact being considered.
5. **Staging → live installation:** downloaded files remain inert in staging until validation succeeds. Installation must use a deployment-aware strategy and must not overwrite package-manager-owned files.
6. **Updater → operating system:** filesystem replacement, process launch, permissions, and restart behavior are platform-specific operations with explicit capability limits.

## Adversaries and failure sources

| Source | Examples | Required defense |
|---|---|---|
| Network attacker | Response tampering, redirect manipulation, truncation, replay | HTTPS validation, bounded redirects, authenticated metadata, digest verification |
| Compromised or malicious provider | Wrong asset, stale release, cross-product artifact | Treat provider output as discovery only; verify signed product/channel/target metadata |
| Malicious or compromised release account | Unauthorized release or replaced asset | Signing keys kept outside provider credentials; signed metadata and key lifecycle controls |
| Malicious artifact | Path traversal, symlinks, unexpected executables, oversized archive | Size limits, safe extraction rules, staging isolation, path and link validation |
| Local unprivileged process | Replacing staged files, symlink/reparse-point races, tampering with recovery state | Restrictive permissions, safe file creation, revalidation, transaction integrity |
| Process or machine failure | Crash, forced termination, power loss, disk full | Durable transaction state, cleanup/recovery rules, no partial live update |
| Configuration mistake | Wrong product ID, untrusted key, package-manager install treated as portable | Typed validation, fail-closed defaults, explicit install mode and compatibility checks |

A fully compromised host process, operating system kernel, or machine administrator is outside the protection boundary: updater3000 cannot guarantee integrity against an attacker who can arbitrarily modify its memory or privileged filesystem state.

## Security invariants

The implementation and tests should preserve these invariants:

1. No artifact is installed or executed before its authenticated metadata and bytes have been verified.
2. A provider response, TLS connection, adjacent checksum file, or valid entitlement alone is never sufficient proof of artifact authenticity.
3. Signed metadata is bound to the expected product, channel, version, platform/architecture, asset identity, size, and digest.
4. Unknown keys, malformed metadata, invalid signatures, mismatched digests, incompatible targets, expired metadata, and prohibited downgrades fail closed.
5. Redirect count, connection time, total time, response size, archive expansion, and other attacker-controlled resource use are bounded.
6. Downloads and extraction happen outside the live installation. A failed update leaves the currently installed application usable whenever the selected platform strategy can guarantee that.
7. Package-manager-owned files are never silently replaced. The updater delegates to the owning manager or reports that the install mode is unsupported.
8. Recovery logic never treats an unverified staged artifact as trusted after restart.
9. Entitlement checks and artifact authenticity are separate decisions.
10. A provider or host callback cannot bypass mandatory verification or gain arbitrary process/filesystem authority inside the core.

## Protocol requirements

Before defining a custom metadata format, evaluate The Update Framework (TUF) and other established update-security specifications. The protocol decision must address:

- Root trust bootstrap, key identifiers, rotation, revocation, and recovery.
- Metadata versioning, expiry, rollback protection, and freeze-attack resistance.
- Product, channel, version, target, asset size, and digest binding.
- Canonical serialization and exact signature coverage.
- Minimum supported updater version and protocol migration.
- Offline behavior and the consequences of unavailable or expired metadata.

Do not invent a custom signing envelope merely to make the first implementation smaller. If a custom format is ultimately selected, document why established formats do not fit and specify the properties above before shipping it.

## Abuse cases that must be tested

- HTTP error responses and redirects to disallowed schemes.
- Missing, incorrect, expired, malformed, or rotated signing keys.
- Metadata for a different product, channel, version, or target.
- Correct metadata paired with modified, truncated, oversized, or substituted bytes.
- Replay of old metadata and attempts to downgrade to a vulnerable version.
- Archive entries containing absolute paths, parent traversal, symlinks, or platform-specific reparse points.
- Disk-full, permission-denied, interrupted-download, and interrupted-install scenarios.
- Recovery after termination at each durable transaction boundary.
- Package-manager-owned installations presented to the updater as app-owned directories.

Tests for network and filesystem failure cases should use deterministic local fixtures. They must not depend on public services or live release accounts.

## Open decisions

These are deliberately unresolved until supported by evidence and explicit project decisions:

- Initial supported operating systems and architectures.
- TUF adoption versus a justified alternative.
- Implementation language and C-compatible ABI details.
- License for reuse as a third-party library.
- Initial install modes and platform-specific helper requirements.
- Whether archive extraction belongs in the core or a narrowly scoped platform layer.

## Current prototype status

The existing Windows DLL/LuaJIT prototype is not production-ready against this threat model. In particular, it lacks authenticated release metadata, complete staging and installation transactions, rollback/downgrade protection, durable recovery, and deterministic security tests. The current downloader hardening is an incremental improvement, not a claim that these broader guarantees are implemented.
