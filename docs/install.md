# Verified target installation

The primary integration is the standalone Go executable:

```sh
updater3000 install --config update-request.json
```

The JSON request supplies the TUF repository, trusted initial root, state directory, target identity or exact signed target query, installation root, and relative destination. Paths for the trusted root, state directory, and installation root are resolved relative to the request file.

The executable:
1. Loads the provisioned trusted TUF root.
2. Refreshes and verifies repository metadata.
3. Selects the requested target from authenticated metadata.
4. Downloads and verifies its length and hashes.
5. Validates the destination and opens the installation root with Go's `os.Root` APIs.
6. Recovers any previous transaction for that destination.
7. Writes and flushes a complete staged file beside the destination.
8. Writes a transaction journal before moving the live file.
9. Replaces the destination and removes the backup and journal after commit.

If the process stops between the two renames, the next install restores the previous file. If the new file was already installed, the next install keeps it and finishes cleanup. Ambiguous or malformed journal state fails closed. This is single-file recovery, not a multi-file transaction or a universal power-loss guarantee.

## Updater state directory

`state_dir` stores cached TUF metadata and verified target files. It must be writable only by the intended application identity and trusted administrators.

- On POSIX systems, updater3000 creates the directory tree with mode `0700` and reapplies that mode to each directory it prepares.
- On Windows, Go's `os.Chmod` does not establish a restrictive Windows DACL. Choose a location whose inherited or explicit ACL grants access only to the application identity and trusted administrators. Do not use a shared or broadly writable directory.
- Keep the state directory stable between update checks so persisted TUF metadata versions remain available. Do not share it between unrelated applications or trust roots.

The trusted root is public trust configuration, not a secret. Provision it through a trusted application installation/update channel. Never fetch an initial root from the repository and trust it on first use.

## Windows locked executables

A running executable or loaded DLL may not be replaceable while the host process is alive. Set `install_after_exit: true` and provide `wait_pid` in the request:

- updater3000 downloads and authenticates the target with TUF.
- It stages the verified bytes inside the installation root.
- It starts another instance of the same updater executable in private helper mode.
- The helper waits for the supplied host process ID to exit, rechecks the staged SHA-256 digest, and performs the journaled replacement.

The host should launch updater3000 and then exit. The command returns after the helper starts; it does not mean the replacement has completed, and it does not automatically restart the application. There is no separate helper binary to package.

On Linux and macOS, close the application before asking updater3000 to replace a running executable or loaded shared library. The process-wait handoff is currently Windows-only.

Existing regular-file permissions are preserved; a new file defaults to mode 0755. Package-manager-owned files are not supported and must be updated through their package manager.
