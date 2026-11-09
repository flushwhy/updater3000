# Jenkins CI and release policy

Jenkins is the CI system of record for updater3000. The pipeline is intentionally split by capability so new machines can be added without tying jobs to hostnames.

## Current PR pipeline

Every pull request runs three parallel stages:

| Stage | Jenkins node label | Responsibility |
|---|---|---|
| Analysis and security | `analysis` | Shell syntax, Gitleaks, Go formatting, module integrity, `go vet`, race-enabled tests, and Go vulnerability checks |
| Linux build | `build` | Native Linux tests, Linux shared library, and C reference host |
| macOS build | `mac-build` | Native macOS tests, macOS dynamic library, and C reference host |

The analysis stage targets the Pi's `analysis` capability label, the Linux build targets `build`, and the macOS stage targets `mac-build`. Assign both `analysis` and `build` to the Raspberry Pi if it is the worker for both jobs; its two executors allow the stages to run concurrently. Keep `lowpower` on that node as a scheduling hint for memory-constrained work.

During the transition from the original C/Lua prototype to the Go core, the analysis stage always runs shell syntax validation and Gitleaks. It skips only Go-specific checks when a checked-out ref has no `go.mod`. The Linux and macOS build scripts report a clear skip until the Go core and native reference host are present. Once the Go core is the project baseline, remove these compatibility skips so missing Go files or build targets fail CI.

The scripts are kept in `ci/jenkins/` so they can also be run locally and from other CI systems.

## Agent labels

Labels describe capabilities, not machine names. Assign multiple labels to a node where appropriate.

| Machine / future pool | Labels |
|---|---|
| Raspberry Pi (Linux ARM64) | `analysis`, `build`, `lowpower` |
| Mac | `mac-build` |
| Future Linux x86-64 worker | `linux-x64-build analysis` |
| Future Windows worker | `windows-build windows-x64-build` |
| Future isolated release worker | `release` |

Keep executors modest on small machines. Do not give the Pi more concurrent compiler-heavy jobs than its memory and thermal limits can sustain. Jenkins will queue work when a matching label has no idle executor.

When a new platform is introduced, add a dedicated stage and a native script. Do not silently replace a native test with cross-compilation and call the platform tested.

## Jenkins controller layout

**Start with one Jenkins controller and multiple agents.** Jenkins node labels are scoped to a controller; a label on the Mac controller does not make that Mac available to a different Raspberry Pi controller.

If separate Jenkins controllers are needed later, use a coordinator/federation pattern:

1. One controller owns the GitHub Multibranch Pipeline and the aggregate PR result.
2. It dispatches platform jobs to the other controllers through authenticated, narrowly scoped remote-job credentials.
3. Each worker controller reports a distinct result (for example, `Jenkins / macOS` and `Jenkins / Linux ARM64`).
4. The coordinator waits for every required result and publishes one aggregate success/failure for the commit.
5. A controller outage or missing required result must fail or remain pending; it must never be interpreted as success.

Do not configure two independent controllers to publish the same GitHub status context. That makes branch protection ambiguous. Keep the orchestration and aggregation outside PR-controlled source code.

## Jenkins setup

Use a Multibranch Pipeline with GitHub Branch Source:

- Discover branches and origin pull requests.
- Build pull requests using the merge result, so CI tests the proposed change against its target branch.
- Enable webhook-driven indexing/builds; retain periodic indexing as a recovery mechanism.
- Configure the GitHub credential in the Branch Source configuration, not in the Jenkinsfile.
- Require the Jenkins PR status in branch protection after the first successful end-to-end run.

Required Jenkins capabilities are Pipeline/Declarative Pipeline, Git, GitHub Branch Source, and Credentials Binding. Install tools on agents rather than downloading unpinned binaries during a build.

### Agent prerequisites

All build agents:

- Go 1.25.x (matching the module's declared toolchain).
- Git and a C compiler.
- Network access to the Go module proxy and the vulnerability database.
- Gitleaks installed and available on the analysis agent.

Linux ARM64:

- GCC or Clang with the standard C development toolchain.

macOS:

- Xcode Command Line Tools / Apple Clang.

Keep Go and scanner versions consistent across agents. Record toolchain upgrades in a normal reviewed PR.

## PR and commit conventions

Use Conventional Commits for commit and squash-merge titles:

- `feat:` new behavior or API
- `fix:` bug fix
- `security:` security hardening
- `test:` tests or fixtures
- `build:` build and packaging
- `ci:` CI infrastructure
- `docs:` documentation
- `refactor:` behavior-preserving restructuring
- `chore:` maintenance

Use a scope where it helps, for example `fix(installer): reject symlink destinations`. Mark breaking changes with `!` and document the migration, especially for C ABI changes.

Suggested branch names: `feat/<topic>`, `fix/<topic>`, `security/<topic>`, `docs/<topic>`, and `ci/<topic>`.

Use pull requests for all changes to the protected default branch. Keep changes focused and preserve the existing stacked-PR order. Do not merge a dependent PR before its base is merged and the dependent branch has been updated and revalidated.

## Security expectations for every PR

- No release or TUF signing secrets are available to PR builds.
- Gitleaks scans the checked-out Git history even while the Go core is not present.
- `govulncheck` checks reachable Go vulnerabilities once the Go module exists.
- `go vet` and race-enabled tests run on the analysis agent once the Go module exists.
- Native Linux and macOS tests/builds run independently once the Go implementation is the baseline.
- Tests use deterministic local fixtures; CI must not depend on a public update server or live signing service.
- A failing or unavailable required agent is not a passing result.

Do not put a write-enabled GitHub token in a PR Pipeline environment. Jenkinsfile content is part of the pull request and must be treated as untrusted. GitHub status reporting should be handled by the Branch Source integration or a separate trusted reporter job. If a consolidated PR comment is added later, it must be generated by trusted controller-side code and update one existing comment rather than exposing comment credentials to PR code.

Treat every PR checkout and Jenkinsfile as untrusted code. Set the controller executor count to zero; run PR jobs only on dedicated agents that have no release/signing credentials, no production access, no shared privileged Docker/Podman socket, and no sensitive files in their home directories. Use separate OS accounts or disposable workspaces for build jobs, clean workspaces between runs, and restrict agent-to-controller access to the Jenkins remoting channel. Do not reuse the same worker for trusted release signing and untrusted PR builds.

## Release Please and maintenance branches

Release Please owns version calculation, changelogs, release PRs, Git tags, and GitHub Releases. Jenkins remains the build/test system; it does not calculate versions.

- `main` is the current development/release line and uses normal SemVer bumps (`fix` → patch, `feat` → minor, breaking change → major).
- Maintenance lines use `release/1.x`, `release/2.x`, and so on. Create each from the corresponding released major line, then backport fixes with reviewed PRs.
- The Release Please workflow targets whichever supported branch received the push. Each branch carries its own `.release-please-manifest.json`, so a maintenance release cannot change `main`'s version.
- Maintenance branches force `always-bump-patch`. Even a backported `feat:` commit produces a patch release on that line; it cannot accidentally advance the maintenance branch's minor or major version.
- Tags and GitHub Releases use the normal `vX.Y.Z` format across all lines. Keep version tags unique; do not reuse a tag across branches.

The repository starts with `version.txt` and the manifest at `0.0.0` as an unpublished bootstrap baseline. Release Please derives the first real release from Conventional Commits; do not create a `v0.0.0` tag.

### One-time GitHub setup

- Add a repository Actions secret named `RELEASE_PLEASE_TOKEN`. Use a fine-grained PAT or GitHub App token with **Contents: read/write**, **Pull requests: read/write**, and **Issues: read/write** for this repository.
- In Settings → Actions → General, allow GitHub Actions to create pull requests.
- Keep the Jenkins GitHub Branch Source webhook enabled and discover both origin PRs and the `main` / `release/**` branches.

The dedicated token is intentional: Release Please-created PRs and tags must be able to trigger downstream CI and webhook consumers. The default `GITHUB_TOKEN` suppresses workflow runs for events it creates. Never expose this token to Jenkins PR jobs or check it into the repository.

### Release flow

1. Create a focused branch and use Conventional Commit messages.
2. Open a PR and wait for all required Jenkins stages and review.
3. Squash-merge with a Conventional Commit title. Release Please opens or updates the release PR for that branch.
4. Review the generated version and changelog, then merge the Release Please PR to create the `vX.Y.Z` tag and GitHub Release.
5. For a maintenance fix, backport it to the matching `release/X.x` branch. Release Please will create a patch-only release PR for that line.
6. Build and publish release binaries with checksums and an SBOM only after the tagged source passes the full platform build. Artifact publication is a separate Jenkins/release step; the current Jenkins pipeline validates PRs and archives build outputs but does not yet attach binaries to GitHub Releases.
7. Keep TUF metadata/signing keys outside ordinary build agents. Perform root/metadata signing through a separately controlled signing process; never inject long-lived signing keys into PR or general build jobs.

Do not treat a GitHub Release as proof that its binaries passed Jenkins. Tag-triggered full-platform build and artifact publication must be configured and verified before claiming automated binary releases.
