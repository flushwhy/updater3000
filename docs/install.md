# Verified target installation

`Client.InstallTarget` installs one TUF target into an application-owned installation root.

```go
err := client.InstallTarget(
    "windows/x86_64/my-app.exe",
    "C:/Apps/MyApp",
    "MyApp.exe",
)
```

The target is authenticated by TUF before the live destination is touched. The core:

1. Validates the destination as a portable relative path.
2. Opens the installation root with Go's `os.Root` APIs and rejects path escapes.
3. Recovers any previous transaction for that destination.
4. Writes and flushes a complete staged file beside the destination.
5. Writes a small transaction journal before moving the live file.
6. Moves the previous file to a same-directory backup, then renames the staged file into place.
7. Removes the backup and journal after the replacement is committed.

If the process stops between the two renames, the next install restores the previous file. If the new file was already installed, the next install keeps it and finishes cleanup. Ambiguous or malformed journal state fails closed. This is single-file recovery, not a multi-file transaction or a universal power-loss guarantee.

## Windows locked executables and DLLs

A running executable or loaded DLL may not be renameable on Windows. Use `Client.InstallTargetAfterExit` or the C ABI's `updater_install_target_after_exit`:

- The core downloads and authenticates the target with TUF.
- It stages the verified bytes inside the installation root and launches `updater3000-helper.exe`.
- The helper waits for the current process to exit, rechecks the staged SHA-256 digest, then uses the same journaled replacement path.
- The API returns when the helper starts. It does not mean the replacement has completed, and it does not automatically restart the application.

Ship the helper executable beside the updater library. The helper is Windows-only; other platforms return an unsupported-operation error. A real Windows integration test holding an executable and loaded DLL open is still required before claiming beta support.

Existing regular-file permissions are preserved; a new file defaults to mode 0755. Package-manager-owned files are not supported and must be updated through their package manager.
