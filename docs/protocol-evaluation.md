# Update protocol decision

> Status: TUF is selected and implemented as the metadata and artifact trust layer. This document records the decision and the remaining integration work.

## Decision

Use [The Update Framework (TUF)](https://theupdateframework.io/) through the maintained Go implementation, `github.com/theupdateframework/go-tuf/v2`. Do not build a project-specific signing envelope or reimplement TUF's metadata state machine.

The current implementation is pure Go. A standalone executable with a bounded JSON request file is the integration boundary for all host languages; Go applications may also import the Go package.

## Why TUF

TUF separates trust into root, targets, snapshot, and timestamp roles:

- **Root** defines trusted keys and signing thresholds and authorizes root rotation.
- **Targets** binds artifact names to their sizes and cryptographic hashes.
- **Snapshot** binds a consistent set of metadata versions.
- **Timestamp** provides freshness information and helps clients detect freeze attacks.
- **Delegations** allow release authority to be scoped without inventing a new protocol.

This addresses key rotation, signing authority separation, artifact substitution, rollback, and freeze concerns more safely than a custom sidecar signature format.

TUF metadata is JSON because it is the protocol's wire format. updater3000 does not require a separate JSON host-configuration file.

## Implementation

The Go core currently:

- Initializes from a trusted root provisioned by the host application.
- Uses go-tuf v2 for metadata refresh and target verification.
- Requires HTTPS repository URLs and HTTPS redirects.
- Enforces a maximum target size before downloading.
- Stages verified targets and replaces one file inside an application-owned root.
- Exposes the functionality through a small standalone CLI.

Deterministic integration tests exercise two-root rotation, successful target installation, rejection of a tampered target without changing the live file, expired timestamp rejection, malformed signed custom metadata, and mismatches for all five target-selection fields.

## What TUF does not provide

TUF authenticates repository metadata and target bytes. It does not implement:

- Application version/channel/platform selection policy.
- GitHub Releases, Gumroad, or other provider discovery/entitlement adapters.
- Archive extraction or multi-file install transactions.
- Filesystem replacement, restart, rollback, or crash recovery.
- Package-manager ownership detection and delegation.
- Host UI, consent, or restart behavior.

Those remain updater3000 responsibilities or host responsibilities as defined in [project direction](project-direction.md).

## Remaining protocol tests

Before beta, add deterministic tests for:

- Root metadata expiry.
- Rollback and freeze attempts.
- Invalid and insufficient-threshold signatures.
- Delegated target roles.
- CLI request and install-mode compatibility policy (product, channel, version, platform, and architecture mismatch cases are already covered).
- Interrupted metadata/target downloads and corrupted local metadata state.

The client must continue to fail closed. A host may let an already-installed application continue running when the repository is unavailable, but it must not install unverified bytes.

## Key operations

Keep root keys offline, use threshold signing, and separate routine release keys from root authority. Routine Targets-key rotation is authorized by root metadata. Catastrophic loss or compromise of the root threshold requires a recovery path provisioned outside the update repository.

See [trust and key lifecycle](trust-and-key-lifecycle.md) for key custody, rotation, loss, and compromise handling.
