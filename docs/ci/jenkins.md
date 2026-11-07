# Jenkins CI and release policy

Jenkins is the CI system of record for updater3000. The pipeline is intentionally split by capability so new machines can be added without tying jobs to hostnames.

## Current PR pipeline

Every pull request runs three parallel stages:

| Stage | Jenkins node label | Responsibility |
|---|---|---|
| Analysis and security | `analysis` | Shell syntax, Gitleaks, Go formatting, module integrity, `go vet`, race-enabled tests, and Go vulnerability checks |
| Linux build | `build` | Native Linux tests, Linux shared library, and C reference host |
| macOS build | `mac-build` | Native macOS tests, macOS dynamic library, and C reference host |

The Linux stage is intended for the Raspberry Pi agent. The macOS stage is pinned to a Mac agent. The analysis label can be assigned to the Pi initially and moved to a faster/general-purpose analysis worker as the fleet grows.

During the transition from the original C/Lua prototype to the Go core, the analysis stage always runs shell syntax validation and Gitleaks. It skips only Go-specific checks when a checked-out ref has no `go.mod`. The Linux and macOS build scripts report a clear skip until the Go core and native reference host are present. Once the Go core is the project baseline, remove these compatibility skips so missing Go files or build targets fail CI.

The scripts are kept in `ci/jenkins/` so they can also be run locally and from other CI systems.

## Agent labels

Labels describe capabilities, not machine names. Assign multiple labels to a node where appropriate.

| Machine / future pool | Labels |
|---|---|
| Raspberry Pi (Linux ARM64) | `build linux-build arm64-build analysis` |
| Mac | `mac-build darwin-build` |
| Future Linux x86-64 worker | `build linux-build linux-x64-build analysis` |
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

## Commit, merge, and release flow

1. Create a focused branch and use Conventional Commit messages.
2. Open a PR with the risk, security impact, ABI impact, tests, and supported-platform impact documented.
3. Wait for all required Jenkins stages and review. Fixes push to the same PR and trigger a fresh build.
4. Squash-merge using the reviewed Conventional Commit PR title. Never push directly to the protected default branch.
5. Version releases with SemVer: patch for compatible fixes, minor for backward-compatible functionality, major for incompatible public API/ABI changes.
6. Cut a release only from a reviewed commit on the protected default branch. Use an annotated `vX.Y.Z` tag and require a clean, successful full-platform build.
7. Publish release binaries with checksums and an SBOM. Keep the release draft until a maintainer reviews the exact artifacts and provenance.
8. TUF metadata/signing keys must remain outside ordinary build agents. Perform root/metadata signing through a separately controlled signing process; never inject long-lived signing keys into PR or general build jobs.

The initial Jenkins pipeline validates PRs and archives native build outputs. Automated GitHub release publication and TUF signing are deliberately separate follow-up work; they should only be enabled after the release credentials, artifact retention, and signing procedure are configured and tested.
