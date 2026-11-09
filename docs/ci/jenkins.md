# Jenkins CI and release policy

Jenkins is the CI system of record for updater3000. Linux PR validation bootstraps pinned tools into a temporary directory on the agent; macOS validation stays native.

## Current PR pipeline

Every pull request runs two parallel stages:

| Stage | Jenkins node label | Responsibility |
|---|---|---|
| Linux quality and build | `build && linux` | Temporary Go 1.25.0, Gitleaks 8.24.3, Zig C toolchain, `govulncheck`, formatting, module integrity, `go vet`, race-enabled tests, Linux shared library, and C reference host |
| macOS build | `mac-build && unix` | Native macOS tests, macOS dynamic library, and C reference host |

The Linux stage runs `ci/jenkins/bootstrap-linux.sh`. It downloads pinned Go, Gitleaks, and Zig releases, verifies their published SHA-256 checksums, installs pinned `govulncheck` into the same temporary tool directory, and runs all checks with temporary Go caches. The directory is removed when the stage exits. No container runtime, host Go installation, host C compiler, or system-wide package installation is required.

The Linux bootstrap supports x86-64 and ARM64. It needs basic agent utilities (Bash, curl, tar, xz, sha256sum, sed, grep, and tr), outbound HTTPS access to go.dev, ziglang.org, GitHub Releases, the Go module proxy, and the Go vulnerability database, plus enough temporary disk space for downloaded toolchains and Go caches. Toolchains are downloaded on each clean run rather than cached in a container image.

The macOS stage stays native because a Linux toolchain cannot produce or test a native macOS dynamic library. It continues to use Go's toolchain selection for Go 1.25.0. The Mac agent needs Go 1.21+ as a bootstrap, Git, and Xcode Command Line Tools / Apple Clang.

Run locally on Linux with `bash ci/jenkins/bootstrap-linux.sh bash -c "bash ci/jenkins/analyze.sh && bash ci/jenkins/build-linux.sh"`. On macOS, run `bash ci/jenkins/build-macos.sh`.

## Agent labels

Labels describe capabilities, not machine names.

| Machine / future pool | Labels |
|---|---|
| Raspberry Pi (Linux ARM64) | `build`, `lowpower` |
| Mac | `mac-build` |
| Future Linux x86-64 worker | `build` |
| Future Windows worker | `windows-build windows-x64-build` |
| Future isolated release worker | `release` |

Keep executors modest on small machines. The Linux bootstrap downloads a compiler toolchain and Go dependencies, so avoid concurrent memory-heavy jobs on the Pi. Jenkins queues work when no matching executor is idle. Add a dedicated stage and native script for each new platform; do not call cross-compilation a native test.

## Jenkins controller layout

**Start with one Jenkins controller and multiple agents.** Jenkins node labels are scoped to a controller; a label on the Mac controller does not make that Mac available to a different Raspberry Pi controller.

If separate Jenkins controllers are needed later, use a coordinator/federation pattern:
1. One controller owns the GitHub Multibranch Pipeline and aggregate PR result.
2. It dispatches platform jobs to other controllers through authenticated, narrowly scoped remote-job credentials.
3. Each worker reports a distinct result (for example, `Jenkins / macOS` and `Jenkins / Linux ARM64`).
4. The coordinator waits for every required result and publishes one aggregate result.
5. A controller outage or missing result must fail or remain pending, never count as success.

Do not configure two independent controllers to publish the same status context.

## Jenkins setup

Use a Multibranch Pipeline with GitHub Branch Source:
- Discover branches and origin pull requests.
- Build pull requests using the merge result.
- Enable webhook-driven indexing/builds and retain periodic indexing as recovery.
- Configure GitHub credentials in Branch Source, not the Jenkinsfile.
- Require Jenkins PR status in branch protection after the first successful end-to-end run.

Required Jenkins capabilities are Pipeline/Declarative Pipeline, Git, GitHub Branch Source, and Credentials Binding.

## PR and commit conventions

Use Conventional Commits: `feat:`, `fix:`, `security:`, `test:`, `build:`, `ci:`, `docs:`, `refactor:`, and `chore:`. Use scopes where useful and mark breaking changes with `!`.

Use pull requests for all changes to the protected default branch. Keep changes focused and preserve stacked-PR order. Do not merge dependent PRs before their base is merged and they are updated/revalidated.

## Security expectations for every PR

- No release or TUF signing secrets are available to PR builds.
- Gitleaks scans checked-out Git history.
- `govulncheck` checks reachable Go vulnerabilities.
- `go vet` and race-enabled tests run on Linux.
- Native Linux and macOS tests/builds run independently.
- Tests use deterministic local fixtures, not a public update server or live signing service.
- A failing or unavailable required agent is not a passing result.

Treat every PR checkout and Jenkinsfile as untrusted. Set controller executors to zero; run PR jobs only on dedicated agents without release/signing credentials, production access, privileged shared runtime sockets, or sensitive home-directory files. Clean workspaces between runs. Do not reuse a worker for trusted signing and untrusted PR builds.

## Release Please and maintenance branches

Release Please owns version calculation, changelogs, Git tags, and GitHub Releases. Jenkins remains the build/test system.
- `main` uses normal SemVer bumps.
- Maintenance lines use `release/1.x`, `release/2.x`, and so on, with patch-only backports.
- Each branch carries its own `.release-please-manifest.json`.
- Tags and GitHub Releases use `vX.Y.Z`; never reuse a tag.
- The initial `0.0.0` manifest is an unpublished bootstrap baseline; do not tag it.

### One-time GitHub setup

- Add `RELEASE_PLEASE_TOKEN` with Contents, Pull requests, and Issues read/write access for this repository.
- Allow GitHub Actions to create pull requests.
- Keep Jenkins Branch Source webhooks enabled for PRs and supported branches.

Never expose the release token to Jenkins PR jobs.

### Release flow

1. Create a focused branch with Conventional Commit messages.
2. Open a PR and wait for Jenkins and review.
3. Squash-merge with a Conventional Commit title.
4. Review and merge the Release Please PR to create the tag/release.
5. Backport maintenance fixes to the matching `release/X.x` line.
6. Publish binaries only after tagged source passes full platform builds; artifact publication is a separate Jenkins step and is not yet configured.
7. Keep TUF signing keys outside ordinary build agents.

A GitHub Release alone is not proof that binaries passed Jenkins.
