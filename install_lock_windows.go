//go:build windows

package updater

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

func tryLockFileOS(f *os.File) (bool, error) {
	var ol syscall.Overlapped
	const (
		lockfileFailImmediately = 0x00000001
		lockfileExclusiveLock   = 0x00000002
		errLockViolation        = syscall.Errno(33)
	)
	r1, _, err := procLockFileEx.Call(uintptr(syscall.Handle(f.Fd())), uintptr(lockfileExclusiveLock|lockfileFailImmediately), 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
	if r1 != 0 {
		return true, nil
	}
	if errors.Is(err, errLockViolation) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return false, syscall.EINVAL
}

func unlockFileOS(f *os.File) error {
	var ol syscall.Overlapped
	r1, _, err := procUnlockFileEx.Call(uintptr(syscall.Handle(f.Fd())), 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
	if r1 != 0 {
		return nil
	}
	if err != nil {
		return err
	}
	return syscall.EINVAL
}

var (
	modkernel32      = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = modkernel32.NewProc("LockFileEx")
	procUnlockFileEx = modkernel32.NewProc("UnlockFileEx")
)
