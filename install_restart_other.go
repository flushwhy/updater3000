//go:build !windows

package updater

import "errors"

func scheduleInstallAfterExit(string, string, string, []byte, int, string, int64) error {
	return errors.New("install-after-exit is currently supported only on Windows")
}
