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

func scheduleInstallAfterExit(installRoot, destination, helperPath string, data []byte) error {
	rootPath, err := filepath.Abs(installRoot)
	if err != nil { return fmt.Errorf("resolve installation root: %w", err) }
	helper, err := filepath.Abs(helperPath)
	if err != nil { return fmt.Errorf("resolve helper path: %w", err) }
	info, err := os.Stat(helper)
	if err != nil { return fmt.Errorf("find Windows restart helper: %w", err) }
	if !info.Mode().IsRegular() { return fmt.Errorf("Windows restart helper is not a regular file") }

	root, err := os.OpenRoot(rootPath)
	if err != nil { return fmt.Errorf("open installation root: %w", err) }
	defer root.Close()
	parent := path.Dir(destination)
	if parent != "." {
		if err := root.MkdirAll(parent, 0755); err != nil { return err }
	}
	id, err := transactionID()
	if err != nil { return err }
	stage := path.Join(parent, "."+path.Base(destination)+".updater-restart-"+id+".tmp")
	file, err := root.OpenFile(stage, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil { return fmt.Errorf("create restart staging file: %w", err) }
	n, writeErr := file.Write(data)
	if writeErr == nil && n != len(data) { writeErr = fmt.Errorf("short write while staging target") }
	if writeErr == nil { writeErr = file.Sync() }
	closeErr := file.Close()
	if writeErr != nil { _ = root.Remove(stage); return writeErr }
	if closeErr != nil { _ = root.Remove(stage); return closeErr }

	digest := sha256.Sum256(data)
	command := exec.Command(helper, "--apply", strconv.Itoa(os.Getpid()), rootPath, destination, stage, hex.EncodeToString(digest[:]))
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow:true, CreationFlags:0x08000000}
	if err := command.Start(); err != nil {
		_ = root.Remove(stage)
		return fmt.Errorf("start Windows restart helper: %w", err)
	}
	_ = command.Process.Release()
	return nil
}

// RunWindowsInstallHelper waits for the parent application and applies its staged update.
func RunWindowsInstallHelper(args []string) error {
	if len(args) != 6 || args[0] != "--apply" { return fmt.Errorf("usage: updater3000-helper --apply PID ROOT DESTINATION STAGED SHA256") }
	pid, err := strconv.ParseUint(args[1], 10, 32)
	if err != nil || pid == 0 { return fmt.Errorf("invalid parent process ID") }
	if err := waitForProcess(uint32(pid)); err != nil { return fmt.Errorf("wait for application exit: %w", err) }
	return ApplyStagedTarget(args[2], args[3], args[4], args[5])
}

func waitForProcess(pid uint32) error {
	handle, err := syscall.OpenProcess(0x00100000, false, pid) // SYNCHRONIZE
	if err != nil {
		if err == syscall.Errno(87) { return nil } // ERROR_INVALID_PARAMETER: process already exited
		return err
	}
	defer syscall.CloseHandle(handle)
	result, err := syscall.WaitForSingleObject(handle, 0xffffffff) // INFINITE
	if err != nil { return err }
	if result != 0 { return fmt.Errorf("unexpected process wait result: %d", result) }
	return nil
}
