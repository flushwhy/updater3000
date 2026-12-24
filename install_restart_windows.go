//go:build windows

package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"syscall"
)

const processSYNCHRONIZE = 0x00100000

func scheduleInstallAfterExit(installRoot, destination, helperPath string, data []byte, parentPID int, stateDir string, maxTargetSize int64) error {
	rootPath, err := filepath.Abs(installRoot)
	if err != nil {
		return fmt.Errorf("resolve installation root: %w", err)
	}
	helper, err := filepath.Abs(helperPath)
	if err != nil {
		return fmt.Errorf("resolve updater executable: %w", err)
	}
	info, err := os.Stat(helper)
	if err != nil {
		return fmt.Errorf("find updater executable: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("updater executable is not a regular file")
	}

	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return fmt.Errorf("open installation root: %w", err)
	}
	defer root.Close()
	parent := path.Dir(destination)
	if parent != "." {
		if err := root.MkdirAll(parent, 0755); err != nil {
			return err
		}
	}
	id, err := transactionID()
	if err != nil {
		return err
	}
	stage := path.Join(parent, "."+path.Base(destination)+".updater-restart-"+id+".tmp")
	file, err := root.OpenFile(stage, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create restart staging file: %w", err)
	}
	n, writeErr := file.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = fmt.Errorf("short write while staging target")
	}
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		_ = root.Remove(stage)
		return writeErr
	}
	if closeErr != nil {
		_ = root.Remove(stage)
		return closeErr
	}

	parentHandle, err := openInheritableProcessHandle(uint32(parentPID))
	if err != nil {
		_ = root.Remove(stage)
		return fmt.Errorf("open parent process handle: %w", err)
	}

	digest := sha256.Sum256(data)
	command := exec.Command(helper, "--apply", strconv.FormatUint(uint64(parentHandle), 10), rootPath, destination, stage, hex.EncodeToString(digest[:]), stateDir, strconv.FormatInt(maxTargetSize, 10))
	command.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:                 true,
		CreationFlags:              0x08000000,
		AdditionalInheritedHandles: []syscall.Handle{parentHandle},
	}
	if err := command.Start(); err != nil {
		_ = syscall.CloseHandle(parentHandle)
		_ = root.Remove(stage)
		return fmt.Errorf("start updater helper: %w", err)
	}
	_ = syscall.CloseHandle(parentHandle)
	_ = command.Process.Release()
	return nil
}

func openInheritableProcessHandle(pid uint32) (syscall.Handle, error) {
	self, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, err
	}
	src, err := syscall.OpenProcess(processSYNCHRONIZE, false, pid)
	if err != nil {
		return 0, err
	}
	defer syscall.CloseHandle(src)
	var dup syscall.Handle
	if err := syscall.DuplicateHandle(self, src, self, &dup, processSYNCHRONIZE, true, 0); err != nil {
		return 0, err
	}
	return dup, nil
}

// RunWindowsInstallHelper waits for the host application and applies its staged update.
func RunWindowsInstallHelper(args []string) error {
	if len(args) != 8 || args[0] != "--apply" {
		return fmt.Errorf("invalid internal helper invocation")
	}
	handleValue, err := strconv.ParseUint(args[1], 10, 64)
	if err != nil || handleValue == 0 {
		return fmt.Errorf("invalid parent process handle")
	}
	if err := validateDestination(args[3]); err != nil {
		return err
	}
	maxTargetSize, err := strconv.ParseInt(args[7], 10, 64)
	if err != nil || maxTargetSize <= 0 {
		return fmt.Errorf("invalid staged target size limit")
	}
	handle := syscall.Handle(uintptr(handleValue))
	if err := waitForProcessHandle(handle); err != nil {
		return fmt.Errorf("wait for application exit: %w", err)
	}
	return withInstallLock(args[6], args[2], args[3], func() error {
		return applyStagedTargetLocked(args[2], args[3], args[4], args[5], maxTargetSize)
	})
}

func waitForProcessHandle(handle syscall.Handle) error {
	defer syscall.CloseHandle(handle)
	result, err := syscall.WaitForSingleObject(handle, 0xffffffff)
	if err != nil {
		return err
	}
	if result != 0 {
		return fmt.Errorf("unexpected process wait result: %d", result)
	}
	return nil
}
