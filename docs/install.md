# Verified target installation

`Client.InstallTarget` installs one TUF target into an application-owned installation root.

```go
err := client.InstallTarget(
    "windows/x86_64/my-app.exe", // TUF target name
    "C:/Apps/MyApp",             // existing installation root
    "MyApp.exe",                 // relative destination
)
```

The target is authenticated by TUF before the live destination is touched. The core then:

1. Validates the destination as a portable relative path.
2. Opens the installation root with Go's `os.Root` APIs.
3. Creates parent directories beneath that root.
4. Rejects symlinks at the final destination and rejects non-regular existing destinations.
5. Writes the complete verified payload to a unique temporary file in the destination directory.
6. Flushes and closes the staged file, then renames it over the destination.

The staging file is on the same filesystem as the destination. A failure before the rename leaves the previous destination untouched. Existing regular-file permissions are preserved; a new file defaults to mode 0755.

## Current limits

- The operation replaces one file. It does not unpack archives or apply multi-file transactions.
- A loaded or running executable/library may be locked on Windows. In that case replacement fails and the old file remains; a helper-process/restart handoff is still required.
- The operation does not yet maintain a crash-recovery journal or a previous-version backup.
- Atomicity and durability guarantees vary by operating system and filesystem. Do not treat a successful rename as a universal power-loss recovery guarantee.
- Only application-owned installation roots are supported. Package-manager-owned files must be updated through their package manager.

Destinations are slash-separated and relative to the supplied root. Absolute paths, traversal, symlink escapes, reserved Windows device names, alternate data stream syntax, and other non-portable filename characters are rejected.
