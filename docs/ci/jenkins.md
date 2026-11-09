# Jenkins CI and release policy

Jenkins is the CI system of record for updater3000. Platform agents act as reusable runners; Jenkins provisions the pinned Go toolchain and keeps its installation in the agent tool cache.

## Current PR pipeline

Every pull request runs three parallel stages:

| Stage | Jenkins node label | Responsibility |
|---|---|---|
| Linux quality and build | `build && linux` | Go 1.25.0, Gitleaks 8.24.3, `govulncheck` 1.2.0, formatting, module integrity, `go vet`, race-enabled tests, Linux shared library, and C reference host |
| macOS build | `mac-build && unix` | Go 1.25.0, native macOS tests, macOS dynamic library, and C reference host |
| Windows tests | `windows` | Go 1.25.0 and native `go test ./...`, including Windows helper tests; DLL/C-host build is not yet included |

The Jenkinsfile uses the Jenkins Go tool installation named `Go 1.25.0`. Configure it once under **Manage Jenkins → Tools → Go installations**:
- Name: `Go 1.25.0`
- Install automatically: enabled
- Version: `1.25.0`

The Go tool plugin installs the pinned toolchain on each agent and reuses that installation for later builds. Go's module and build caches remain in the agent's normal Go cache directories. Gitleaks and govulncheck are installed at pinned versions with `go install`; their binaries and Go's build cache are reused from the agent home directory. No per-build toolchain bootstrap, temporary tool directory, container runtime, Zig download, or system-wide Go installation is used.

Linux agents need Bash, Git, a native C compiler available as `cc`, and the standard Go toolchain prerequisites. macOS agents need Xcode Command Line Tools / Apple Clang. The Windows agent needs the Jenkins Go tool installation and native Windows Go test prerequisites; a C compiler is not currently used by its stage. Keep agent homes and Go caches persistent between jobs; clean the workspace, not the tool cache.

Run locally after installing Go 1.25.0, Gitleaks 8.24.3, and govulncheck 1.2.0 with `go install`:
```sh
export PATH="$(go env GOPATH)/bin:$PATH"
bash ci/jenkins/analyze.sh
bash ci/jenkins/build-linux.sh
``
On macOS, run `bash ci/jenkins/build-macos.sh`.

## Agent labels

Labels describe capabilities, not machine names.

| Machine / future pool | Labels |
|---|---|
| Raspberry Pi (Linux ARM64) | `build`, `linux`, `lowpower` |
| Mac | `mac-build`, `unix` |
| Future Linux x86-64 worker | `build`, `linux` |
| Windows agent | `windows` |
| Future isolated release worker | `release` |

Keep executors modest on small machines. Jenkins queues work when no matching executor is idle. Add a dedicated stage and native script for each new platform; do not call cross-compilation a native test.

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

Required Jenkins capabilities are Pipeline/Declarative Pipeline, Git, GitHub Branch Source, Credentials Binding, and the Go plugin.

## PR and commit conventions

Use Conventional Commits: `feat:`, `fix:`, `security:`, `test:`, `build:`, `ci:`, `docs:`, `refactor:`, and `chore:`. Use scopes where useful and mark breaking changes with `!`.

Use pull requests for all changes to the protected default branch. Keep changes focused and preserve stacked-PR order. Do not merge dependent PRs before their base is merged and they are updated/revalidated.

## Security expectations for every PR

- No release or TUF signing secrets are available to PR builds.
- Gitleaks scans checked-out Git history.
- `govulncheck` checks reachable Go vulnerabilities.
- `go vet` and race-enabled tests run on Linux.
- Native Linux and macOS tests/builds run independently.
- Native Windows Go tests exercise Windows-only helper code. Windows shared-library and C ABI validation remain outstanding.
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
