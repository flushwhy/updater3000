//go:build !windows

package updater

func enforcePrivateDirACL(string) error { return nil }
