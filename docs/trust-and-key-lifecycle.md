# Update trust and key lifecycle

> Status: proposed architecture. This document defines requirements for key management and recovery; it does not claim that the current prototype implements them.

## Purpose

An updater must remain maintainable when release-signing keys expire, are rotated, are lost, or are compromised. The design must also let an installed application update its executable and shared libraries without trusting an unauthenticated replacement.

The central rule is:

**The updater core owns update trust and installation safety.** A host application supplies its product identity, trusted initial configuration, installation context, and user-facing policy. Optional scripting or provider adapters may help describe where releases are found, but they cannot override verification, downgrade protection, or filesystem safety.

This is a reusable library, not a hosted updater service.

## Keep these identities separate

Several things are easy to call “the key” even though they have different jobs:

| Concept | What it identifies or proves | What it must not be confused with |
|---|---|---|
| Product identity | Which application and release channel an update is for | A cryptographic credential |
| Update trust root | Which metadata-signing authorities the client accepts | A release-server URL or TLS certificate |
| Metadata signing key | Authority to sign a particular class of update metadata | A key embedded in every installed executable |
| Platform code-signing identity | Publisher identity used by platform mechanisms such as Authenticode or code signing | The updater's complete update trust policy |
| Entitlement credential | Whether a user may download or use a product | Proof that downloaded bytes are authentic |
| Installation identity/state | Which local installation is being updated and how it is laid out | A signing key |

A valid license, successful HTTPS request, or platform publisher signature alone does not replace authenticated update metadata. These checks can complement one another, but their responsibilities stay distinct.

## Recommended trust model: TUF

Use The Update Framework (TUF), through a maintained implementation, for update metadata and key lifecycle. Do not invent a custom signed-manifest format or hand-roll signature, expiry, rollback, or freeze protection.

TUF separates trust into metadata roles:

- **Root** defines trusted keys and the threshold required for each role. It is the trust anchor and controls changes to the trust configuration.
- **Targets** authenticates the identity, length, and digest of release artifacts. Delegated target roles can separate authority by product, platform, or release channel when there is a real operational need.
- **Snapshot** binds a consistent set of metadata versions together.
- **Timestamp** provides freshness information and helps clients detect freeze attacks.

The exact metadata format, supported algorithms, thresholds, and client behavior must follow the selected TUF implementation and specification version. updater3000 exposes a bounded JSON request interface through its standalone Go executable rather than exposing TUF internals to host applications.

### Root rotation

A client must not accept a new root merely because a server says it is the new root.

For TUF root rotation, the client advances through root metadata versions in sequence. Each new root version must satisfy the threshold authorization of the currently trusted root and the threshold authorization declared by the new root. The client verifies the chain before replacing its trusted root metadata.

This permits planned key rotation without reinstalling every client, provided the required old and new signing thresholds are available.

### Online release-key rotation

Routine release signing should use keys that are separate from the offline root authority.

If an online Targets signing key is due for rotation or is lost, an authorized root can publish updated role metadata that removes the old key and authorizes its replacement. Clients then accept new target metadata under the new authorized key.

Keep routine release keys narrowly scoped. Do not give an online build machine the root threshold.

## Loss, expiry, and compromise scenarios

### Routine signing key expires or is rotated

1. Use the authorized root threshold to publish new role metadata with the replacement key.
2. Publish target metadata signed by the newly authorized key.
3. Keep old metadata and artifacts available for the supported transition window, if operationally appropriate.
4. Confirm that supported clients can advance metadata and install a release before retiring the old key.

A key's calendar expiry and metadata expiry are not interchangeable. TUF uses metadata versioning and expiry to define freshness. Follow the chosen implementation's key and metadata rules rather than adding a separate home-grown expiry mechanism.

### Online signing key is lost

1. Do not attempt to recover or recreate the lost private key.
2. Use the offline root threshold to authorize a replacement key.
3. Publish fresh metadata and a release signed under the replacement authority.
4. Investigate whether the lost key may have been copied or compromised; loss and compromise require different incident handling.

If the root threshold remains safe, losing an online release key should not strand installed clients.

### Root key is lost

Plan for this before shipping.

- Store root-key backups separately from build infrastructure and routine release credentials.
- Use a threshold so one lost key does not prevent authorized root updates.
- Keep enough independently controlled, recoverable root-key material to satisfy the threshold.
- Exercise the recovery procedure and document who can authorize it.

If enough root private keys are lost that the current threshold can no longer be met, clients cannot cryptographically authenticate a replacement root using the existing trust chain. There is no safe updater-side trick that can infer which replacement key is legitimate.

Recovery then requires a separately provisioned trust path, such as a preconfigured secondary recovery authority or an application reinstall/update distributed through a channel whose trust is already established. That fallback must be designed and tested in advance; it cannot be improvised after all trust anchors are gone.

### Signing key is compromised

Treat compromise as an incident, not ordinary rotation.

1. Stop publishing with the affected key and contain the signing system.
2. Determine which metadata and artifacts may have been signed by the attacker.
3. Use an uncompromised authority with sufficient threshold to revoke the key and authorize replacements.
4. Publish fresh metadata and known-good artifacts.
5. Communicate the incident and minimum safe client/updater version.
6. Review signing logs, build provenance, access controls, and key custody before resuming releases.

If the root threshold itself is compromised, the attacker may be able to authorize arbitrary future trust roots. An in-band update cannot reliably repair a trust anchor that has been fully compromised. Use the separately provisioned recovery path or a trusted reinstall channel.

### Metadata expires or a client has been offline

Expired metadata must not silently become trusted forever. The client should refresh metadata according to TUF rules and fail closed when it cannot establish freshness.

The host application may choose to let the user continue running the already-installed version while updates are unavailable. It must not turn that availability choice into permission to install unverified bytes.

## Installation and replacement are a separate transaction

Authenticating an update does not make replacing a live executable safe. After metadata and artifact verification, updater3000 must:

1. Select the artifact matching product, version, channel, OS, architecture, ABI, and installation mode.
2. Download into a private staging location with bounded size and resource limits.
3. Verify the downloaded length and digest against authenticated target metadata.
4. Validate the declared destination paths against the installation's authorized roots.
5. Prepare backups or a recovery record before changing live files.
6. Apply replacements using a platform-appropriate strategy.
7. Record the completed transaction and clean up only after success is established.

The destinations must not be hardcoded to `bin/` or `lib/`. Applications may place executables and libraries in nonstandard locations. The core should accept explicit installation-relative destinations, while rejecting traversal, unexpected absolute paths, symlink/reparse-point escapes, and unsafe path races.

Replacing a running `.exe` or loaded `.dll`/`.so` may require a helper process, restart handoff, or another platform-specific strategy. Do not claim that replacement is universally atomic. Document and test the guarantees for each supported OS and installation mode.

Package-manager-owned files remain the package manager's responsibility. updater3000 must detect and delegate rather than silently replace those files.

## Core responsibilities and host responsibilities

### updater3000 core

- Maintain and update trusted TUF metadata.
- Enforce metadata signatures, thresholds, versions, expiry, product/channel identity, and rollback/freeze protections.
- Verify artifact length and digest before installation.
- Enforce destination-path and installation-mode policy.
- Stage, apply, and recover updates using documented platform strategies.
- Protect its own update path using the same authenticated trust model.
- Return structured errors that distinguish unavailable metadata, expired metadata, untrusted signatures, incompatible artifacts, unsafe paths, and failed installation.

### Host application

- Supply product identity, current version, channel, and installation context.
- Provision the initial trusted root through a trusted installation/build process.
- Decide update UX, prompting, restart timing, and offline availability policy.
- Protect application-specific secrets and entitlement credentials.
- Provide only the filesystem roots and installation actions the updater is allowed to use.

Lua or another scripting/configuration layer may remain an optional convenience for describing release sources or application-specific layout. It must not be required for ordinary updates and must never be able to bypass core verification or path policy. JSON should not be a mandatory public configuration format.

## Operational key custody

- Keep root private keys offline except during controlled root-metadata ceremonies.
- Use a threshold with independently controlled key holders and backups.
- Keep routine Targets signing keys separate from root keys and build credentials.
- Prefer hardware-backed or otherwise access-controlled signing where practical.
- Do not store private signing keys in the client, repository, release artifact, or ordinary CI variables.
- Audit signing operations and restrict who can publish metadata.
- Test key rotation and recovery with disposable test roots before production.
- Maintain a written incident procedure and a list of people or systems able to satisfy each threshold.

## Minimum acceptance tests

Before calling the update protocol production-ready, test at least:

- A normal update with valid metadata and artifact.
- A modified artifact with an unchanged signed digest.
- Invalid, missing, and insufficient-threshold signatures.
- A routine Targets key rotation.
- Sequential root rotation requiring both old-root and new-root thresholds.
- Loss of one root key while the remaining threshold is still available.
- Loss of enough root keys to meet threshold, confirming the client refuses an unauthenticated replacement root.
- Revocation of a compromised online signing key.
- Expired metadata, stale metadata, and rollback attempts.
- Wrong product, channel, platform, architecture, or installation identity.
- Interrupted download and interrupted installation recovery.
- Executable and shared-library replacement when the target file is in use.
- Unsafe destination paths, traversal, and symlink/reparse-point escape attempts.
- Updater self-update using authenticated metadata.

## Decisions to make before implementation

1. Select and pin a maintained TUF implementation and supported specification version.
2. Define the initial-root provisioning process for each host application.
3. Choose root and delegated-role thresholds and document key custody.
4. Decide whether applications share a trust root or each product has its own. Prefer product-specific roots unless there is a concrete operational reason to share authority.
5. Define the separately provisioned recovery path for catastrophic root loss or compromise.
6. Define supported installation strategies and helper-process behavior per OS.
7. Specify the CLI request and transaction-state formats without exposing cryptographic or filesystem bypasses.

## Non-goals

- Recovering a lost private key from public information.
- Trusting a replacement root solely because it is served over HTTPS.
- Treating a license check as artifact authentication.
- Making every host application implement its own signing, staging, or replacement logic.
- Guaranteeing rollback or atomic replacement on platforms where the filesystem or process model cannot provide it.
- Requiring Lua or JSON as the security protocol or configuration format.

## References

- [The Update Framework specification](https://theupdateframework.github.io/specification/latest/)
- [TUF documentation](https://theupdateframework.io/)
- [go-tuf](https://github.com/theupdateframework/go-tuf)
