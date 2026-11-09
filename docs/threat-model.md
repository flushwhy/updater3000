# updater3000 threat model

> Status: current security baseline for the Go/TUF core. Implemented controls and remaining beta work are called out separately.

## Scope

updater3000 is an embedded client-side updater. The host launches the updater executable with product identity, a trusted initial TUF root, and an application-owned installation root. The executable refreshes metadata, authenticates targets, stages a file, and replaces its destination.

This model covers repository metadata and artifacts through installation. It does not cover the host application's ordinary runtime or a fully compromised OS/kernel/administrator account.

## Assets

- Installed executables and shared libraries.
- Artifact bytes and the metadata that authenticates them.
- Trusted root and persisted TUF metadata state.
- Installation paths and updater staging/cache files.
- User data that updates must not overwrite.
- Product/channel/version policy supplied by the host.

## Trust boundaries

1. **Host → executable:** the bounded JSON request and paths are validated. The host chooses product policy but cannot disable TUF verification.
2. **Network/provider → core:** all responses are untrusted until TUF validates metadata and target bytes. HTTPS protects transport, not release authenticity.
3. **TUF metadata → artifact:** authenticated target metadata binds the target name, length, and hashes to the bytes downloaded.
4. **Staging → installation:** the verified payload is written to a temporary file under the declared installation root before the destination is replaced.
5. **Core → OS filesystem:** replacement and file-lock behavior are platform-specific; the core must fail without corrupting the old file when replacement is not possible.

## Adversaries and defenses

| Threat | Required defense |
|---|---|
| Network tampering or malicious mirror | HTTPS, bounded redirects/timeouts, TUF signatures and target digests |
| Stale or replayed repository metadata | TUF versions and expiry; preserve trusted metadata state |
| Compromised online release key | Keep root authority separate; rotate/revoke through authorized root metadata |
| Lost root threshold | Pre-provision an independent recovery path; no in-band trust reset |
| Wrong or oversized target | Authenticated target metadata, product/target policy, maximum target size |
| Path traversal or symlink escape | Relative destination validation and rooted filesystem operations |
| Partial download or failed replacement | Stage and verify before replacing the live destination |
| Concurrent install calls | Serialize installation within an updater context |
| Package-manager-owned install | Refuse or delegate; never silently overwrite manager-owned files |
| Interrupted single-file replacement | Journaled recovery restores the old or keeps the committed new file; ambiguous state fails closed. Multi-file rollback and universal power-loss guarantees are out of scope |

## Security invariants

1. No artifact is installed before TUF authenticates its metadata and bytes.
2. TLS, a provider response, an adjacent checksum, or entitlement alone never authenticates an artifact.
3. Unknown, malformed, expired, incompatible, or incorrectly signed metadata fails closed.
4. Download size, request time, redirect count, and other attacker-controlled resource use are bounded.
5. Staging and destination paths remain inside the declared application-owned root.
6. A failure before replacement leaves the previous destination untouched.
7. Package-manager-owned files are never silently replaced.
8. Root trust cannot be reset merely because a repository serves a new root.
9. Scripts and provider adapters cannot bypass verification or obtain arbitrary filesystem authority.

## Implemented controls

The current Go core provides:

- TUF metadata verification through go-tuf v2, initialized from a host-provisioned root.
- HTTPS-only repository URLs and redirects, a default request timeout, and a configurable 512 MiB target cap.
- TUF target length/hash verification.
- A POSIX updater-state directory permission restriction (0700).
- A staged, journaled single-file replacement using `os.Root`, with path traversal and symlink-escape protection.
- Recovery tests for interrupted single-file replacement states, including fail-closed handling of ambiguous or missing-file states.
- Per-context install serialization.
- A bounded JSON CLI request with strict field validation and process exit status.
- Tests for root-key rotation, valid installation, tampered-target rejection, expired timestamp metadata, malformed signed custom metadata, every product/channel/version/platform/architecture mismatch, path safety, and cross-platform Go builds.

## Remaining beta security work

- Add tests for rollback/freeze attempts, delegated roles, insufficient signature thresholds, and root metadata expiry.
- Define and enforce the target custom-metadata schema for product, channel, version, OS, architecture, ABI, and install mode.
- Add a native Windows integration test for a genuinely loaded DLL; the current helper test exercises replacement of a locked executable file.
- Add safe archive extraction if archive-based releases are supported.
- Add package-manager detection/delegation or explicitly reject those install modes.
- Build and execute a C ABI smoke test against each produced DLL/SO/dylib; current Jenkins scripts only compile the reference host on Linux/macOS and do not run it.
- Document Windows state-directory ACL assumptions; POSIX mode bits alone do not define Windows ACLs.

## Key custody and recovery

Keep root signing keys offline and separate from routine Targets signing keys. Use a threshold with independently controlled backups. An online Targets key can be replaced through authorized root metadata. If enough root keys are lost or compromised that the existing threshold cannot be met, clients cannot securely authenticate a replacement root in-band. A separately provisioned recovery/reinstall channel must exist before production use.

See [trust and key lifecycle](trust-and-key-lifecycle.md) for the operational recovery model.

## Non-goals

- Protecting against a fully compromised host process, kernel, or administrator.
- Recovering a lost private key from public information.
- Trusting a new root solely because it was delivered over HTTPS.
- Treating a valid license as proof of artifact authenticity.
- Claiming universal atomicity or rollback without platform-specific tests.
