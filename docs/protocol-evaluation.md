# Update protocol evaluation

> Status: recommendation for the next implementation spike. This is not a protocol implementation or a claim of TUF conformance.

## Recommendation

Adopt **The Update Framework (TUF)** for release metadata and artifact authentication. Do not design a project-specific signing envelope.

Keep updater3000-specific policy outside the TUF protocol:
- Product identity, release channel, semantic-version policy, OS/architecture/ABI selection, and install-mode compatibility belong in validated target custom metadata and updater policy.
- TUF authenticates the metadata and target bytes; it does not install applications, decide whether a package-manager-owned install may be replaced, or provide the transaction/recovery layer.
- Providers remain discovery/transport adapters. They must not be trusted to authenticate artifacts.

## Why TUF fits

TUF's four required top-level roles divide trust across root, targets, snapshot, and timestamp metadata. It supports threshold signatures and key rotation, binds target files to hashes and sizes, and uses metadata versions and expiry to detect rollback, mix-and-match, and freeze attacks.

That directly addresses requirements already recorded in the threat model:
- Root metadata bootstraps and rotates trust.
- Timestamp metadata makes stale repository views detectable through short expiry.
- Snapshot metadata prevents mixing metadata from different repository states.
- Targets metadata binds the selected artifact to its digest and length.
- Delegated target roles allow signing authority to be separated by product/channel without changing the client update engine.

TUF metadata is intentionally extensible. updater3000 can carry its product/channel/version/platform/install-mode fields in target custom metadata while retaining standard TUF verification.

## Implementation reality

The official TUF getting-started page lists reference implementations for Python, Go, JavaScript, and Rust; it does not list a C implementation. The official Go implementation, go-tuf v2, includes a client updater API, metadata verification, delegations, and a fetcher interface. The official conformance results currently show go-tuf passing 116 tests with 3 expected failures; python-tuf passes 119 tests.

Implications:
1. **Do not hand-implement TUF in the current C prototype.** The security state machine is too large to recreate casually.
2. **Run a small Go integration spike using go-tuf v2.** Keep the host-facing API C-compatible, but prove that a Go shared library can be built and consumed on the initial supported platforms before choosing Go as the production implementation language.
3. If the Go shared-library/runtime or packaging cost is unacceptable, reassess implementation language before writing a protocol implementation. Do not fall back to a custom metadata format as a shortcut.
4. Use the TUF conformance suite as a release gate for the metadata client, in addition to updater3000-specific tests.

## Boundaries and open decisions

TUF solves secure repository metadata and target retrieval. It does **not** solve:
- Installation strategy, safe extraction, atomic replacement, or rollback.
- Package-manager ownership detection and delegation.
- Provider entitlement (for example, Gumroad license checks).
- Host UI, restart, or user consent.
- Product-specific version ordering and install-mode policy.

The next spike should answer only:
- Can go-tuf v2 be wrapped behind the intended small C ABI without leaking Go types or runtime assumptions?
- Can it build and load as a shared library on the first target platforms?
- Can tests use a deterministic in-process/local fetcher and the official conformance fixtures?
- What state must be persisted between checks to preserve TUF rollback protection?

Do not begin the installer or provider implementations until these questions are answered.

## Sources

- [TUF specification](https://github.com/theupdateframework/specification/blob/master/tuf-spec.md)
- [TUF roles and metadata](https://theupdateframework.org/docs/metadata/)
- [TUF getting started and implementation list](https://theupdateframework.org/docs/getting-started/)
- [go-tuf v2](https://github.com/theupdateframework/go-tuf)
- [TUF client conformance results](https://theupdateframework.github.io/tuf-conformance/)
