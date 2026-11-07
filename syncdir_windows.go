//go:build windows

package updater

import "os"

// Windows does not expose portable directory fsync semantics through os.Root.
// Staged file contents are flushed; incomplete renames are reconciled next run.
func syncDirectory(root *os.Root, name string) error { return nil }
