# Agent notes

## Purpose
Standalone, cross-platform Go updater. A host app launches the executable with a bounded JSON request; updater3000 owns TUF verification, download, staging, single-file install, and recovery. Security bar is high, performance bar is low (one machine, occasional single-app installs). Fe is a reference integration, not a special case.

## Map
- `cmd/updater3000/main.go`: CLI (`install --config`, private `--apply`, `version`); strict request parsing, path resolution. `main_windows.go`/`main_other.go` dispatch the helper.
- `updater.go`: `Config`/`Client`, TUF init/refresh/download, HTTPS validation, private state dirs.
- `selection.go`: exact target selection from signed TUF custom metadata.
- `install.go`: `InstallTarget`, journaled replacement via `os.Root`, destination validation.
- `transaction.go`: journal write/recovery matrix, ambiguous-state failures, orphan restart-stage sweep.
- `install_restart.go`, `install_restart_windows.go`, `install_restart_other.go`: staged install-after-exit, `ApplyStagedTarget`, constant-time digest check.
- `install_lock*.go`: per-destination OS lock under `state_dir/locks` (`LockFileEx` on Windows, `flock` elsewhere).
- `private_dir_windows.go`/`private_dir_other.go`, `remove_inuse.go`, `syncdir_windows.go`/`syncdir_unix.go`: platform primitives.
- Tests: `updater_integration_test.go` (TUF), `install_test.go` (install/recovery), `install_lock_test.go`, `cmd/updater3000/main_test.go`, Windows-only `install_restart_windows_test.go` and `private_dir_windows_test.go`.
- CI: `.github/workflows/ci.yml`, `.github/workflows/security.yml`, `.github/workflows/release-please.yml`, `docs/ci/github-actions.md`.

## Invariants — do not break
- TUF stays authoritative: host-provisioned initial root, go-tuf refresh/root rotation/rollback/freshness, verified length/hash before install. No sidecar signatures, provider checksums, or fetch-on-first-use root. One refresh per `Client`.
- Containment stays inside `os.Root`: keep `validateTargetName`/`validateDestination` and root-relative operations; reject absolute paths, `..`, symlinks, control/reserved names. Do not bypass with direct `os` path operations.
- Keep `subtle.ConstantTimeCompare` for staged-file digests, plus type/size checks and stage cleanup on failure.
- URLs must be HTTPS with a host, no userinfo/query/fragment; redirects HTTPS-only. Request JSON is size-bounded, exactly one object, `DisallowUnknownFields`, exactly one of `target_name`/`target_query`.
- Preserve the `transaction.go` recovery matrix and fail closed on ambiguous state; the error names the exact journal file. Keep directory sync semantics (`syncdir_*`) intact.

## Windows/platform gotchas
- Restart helper passes an inheritable `SYNCHRONIZE` process handle via `AdditionalInheritedHandles`, not a PID; invalid handles fail closed and duplicated handles are closed. Helper takes the install lock before waiting.
- Orphaned `.<dest>.updater-restart-*.tmp` files are swept during recovery; only `ERROR_SHARING_VIOLATION` is ignored so an active helper keeps its file.
- `state_dir` privacy on Windows requires a protected owner-only DACL via `golang.org/x/sys/windows`; `chmod 0700` is insufficient. ACL failure returns an error.
- Loaded DLLs can behave differently from locked EXEs. Keep `install_restart_windows_test.go` covering both; the DLL case uses an explicit exclusive handle because the loader may allow delete sharing.
- One install per destination at a time: lock file in `state_dir/locks`; contention returns `install already in progress for destination`.

## Dependencies and hygiene
Minimal deps. Direct modules: `github.com/sigstore/sigstore`, `github.com/theupdateframework/go-tuf/v2`, `golang.org/x/sys`; keep `go mod tidy -diff` clean. Do not add third-party packages without a clear reason. Do not reintroduce obsolete C/Lua prototype leftovers (`version.txt`, `dummy.dat`, `dummy.dat.sig`) or a parallel signing path.

## Build/test/verify (from CI)
```sh
go mod tidy -diff
go mod verify
gofmt -l .
go vet ./...
go test -race ./...
go test ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/updater3000 ./cmd/updater3000
```
CI runs the race suite on Ubuntu, native tests/vet on Linux, macOS, and Windows, and CGO-free builds on all three. Useful cross-checks:
```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/updater3000.exe ./cmd/updater3000
GOOS=windows GOARCH=amd64 go test -c ./...
```
Windows-only tests are build-tagged and do not execute on Linux/macOS; run them on a Windows/NTFS host before claiming coverage.
