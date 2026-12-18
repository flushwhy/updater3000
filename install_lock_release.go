package updater

import "os"

func tryLockFile(f *os.File) (bool, error) {
	return tryLockFileOS(f)
}

func releaseInstallLock(f *os.File) {
	_ = unlockFileOS(f)
	_ = f.Close()
}
