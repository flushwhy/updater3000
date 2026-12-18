package updater

import (
	"errors"
	"os"
	"runtime"
	"syscall"
)

func isFileInUse(err error) bool {
	if err == nil {
		return false
	}
	if runtime.GOOS != "windows" {
		return false
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		// ERROR_SHARING_VIOLATION (32): an active helper still owns the file.
		return errno == 32
	}
	return false
}

func removeIfNotInUse(root *os.Root, name string) error {
	err := root.Remove(name)
	if err == nil || errors.Is(err, os.ErrNotExist) || isFileInUse(err) {
		return nil
	}
	return err
}
