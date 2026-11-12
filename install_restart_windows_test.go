//go:build windows

package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func TestWindowsHelperSubprocess(t *testing.T) {
	if os.Getenv("UPDATER_LOCK_PATH") != "" {
		handle, err := syscall.CreateFile(
			syscall.StringToUTF16Ptr(os.Getenv("UPDATER_LOCK_PATH")),
			syscall.GENERIC_READ,
			0,
			nil,
			syscall.OPEN_EXISTING,
			syscall.FILE_ATTRIBUTE_NORMAL,
			0,
		)
		if err != nil {
			t.Fatal(err)
		}
		defer syscall.CloseHandle(handle)
		if err := os.WriteFile(os.Getenv("UPDATER_LOCK_READY"), []byte("ready"), 0600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Second)
		return
	}
	if os.Getenv("UPDATER_HELPER") == "1" {
		args := []string{
			"--apply",
			os.Getenv("UPDATER_PARENT_PID"),
			os.Getenv("UPDATER_ROOT"),
			os.Getenv("UPDATER_DESTINATION"),
			os.Getenv("UPDATER_STAGED"),
			os.Getenv("UPDATER_DIGEST"),
		}
		if err := RunWindowsInstallHelper(args); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWindowsHelperReplacesFileAfterLockingProcessExits(t *testing.T) {
	root := t.TempDir()
	destination := "app.exe"
	destPath := filepath.Join(root, destination)
	if err := os.WriteFile(destPath, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}

	ready := filepath.Join(root, "lock.ready")
	holder := exec.Command(os.Args[0], "-test.run=^TestWindowsHelperSubprocess$")
	holder.Env = append(os.Environ(),
		"UPDATER_LOCK_PATH="+destPath,
		"UPDATER_LOCK_READY="+ready,
	)
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = holder.Process.Kill()
		_ = holder.Wait()
	}()

	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("lock-holder process did not acquire the file")
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := installVerifiedFile(root, destination, []byte("direct")); err == nil {
		t.Fatal("direct replacement unexpectedly succeeded while the file was locked")
	}

	payload := []byte("verified replacement")
	stage := ".app.exe.updater-restart-0123456789abcdef01234567.tmp"
	if err := os.WriteFile(filepath.Join(root, stage), payload, 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	helper := exec.Command(os.Args[0], "-test.run=^TestWindowsHelperSubprocess$")
	helper.Env = append(os.Environ(),
		"UPDATER_HELPER=1",
		"UPDATER_PARENT_PID="+strconv.Itoa(holder.Process.Pid),
		"UPDATER_ROOT="+root,
		"UPDATER_DESTINATION="+destination,
		"UPDATER_STAGED="+stage,
		"UPDATER_DIGEST="+hex.EncodeToString(digest[:]),
	)
	if err := helper.Run(); err != nil {
		t.Fatalf("restart helper failed: %v", err)
	}
	if err := holder.Wait(); err != nil {
		t.Fatalf("lock-holder process failed: %v", err)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("installed contents = %q", got)
	}
}
