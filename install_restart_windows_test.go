//go:build windows

package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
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
			os.Getenv("UPDATER_PARENT_HANDLE"),
			os.Getenv("UPDATER_ROOT"),
			os.Getenv("UPDATER_DESTINATION"),
			os.Getenv("UPDATER_STAGED"),
			os.Getenv("UPDATER_DIGEST"),
			os.Getenv("UPDATER_STATE_DIR"),
			os.Getenv("UPDATER_MAX_TARGET_SIZE"),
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
	parentHandle, err := openInheritableProcessHandle(uint32(holder.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(parentHandle)

	helper := exec.Command(os.Args[0], "-test.run=^TestWindowsHelperSubprocess$")
	stateDir := filepath.Join(t.TempDir(), "state")
	helper.Env = append(os.Environ(),
		"UPDATER_HELPER=1",
		"UPDATER_PARENT_HANDLE="+strconv.FormatUint(uint64(parentHandle), 10),
		"UPDATER_ROOT="+root,
		"UPDATER_DESTINATION="+destination,
		"UPDATER_STAGED="+stage,
		"UPDATER_DIGEST="+hex.EncodeToString(digest[:]),
		"UPDATER_STATE_DIR="+stateDir,
		"UPDATER_MAX_TARGET_SIZE="+strconv.FormatInt(defaultMaxTargetSize, 10),
	)
	helper.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: []syscall.Handle{parentHandle}}
	if err := helper.Start(); err != nil {
		t.Fatalf("start restart helper: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	lockPath, err := installLockPath(stateDir, root, destination)
	if err != nil {
		t.Fatal(err)
	}
	lock, err := acquireInstallLock(lockPath)
	if err != nil {
		t.Fatalf("helper held the install lock while waiting for its parent: %v", err)
	}
	releaseInstallLock(lock)
	if err := holder.Wait(); err != nil {
		t.Fatalf("lock-holder process failed: %v", err)
	}
	if err := helper.Wait(); err != nil {
		t.Fatalf("restart helper failed: %v", err)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("installed contents = %q", got)
	}
}

func TestWindowsDLLLockSubprocess(t *testing.T) {
	dll := os.Getenv("UPDATER_DLL_PATH")
	if dll == "" {
		return
	}
	handle, err := windows.LoadLibraryEx(dll, 0, windows.LOAD_LIBRARY_AS_DATAFILE_EXCLUSIVE)
	if err != nil {
		_ = os.WriteFile(os.Getenv("UPDATER_DLL_ERROR"), []byte(err.Error()), 0600)
		t.Fatal(err)
	}
	defer func() { _ = windows.FreeLibrary(handle) }()
	// The loader may open DLLs with FILE_SHARE_DELETE; an explicit exclusive
	// handle keeps the mapped DLL in the same locked state as a running exe.
	file, err := syscall.CreateFile(syscall.StringToUTF16Ptr(dll), syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		_ = os.WriteFile(os.Getenv("UPDATER_DLL_ERROR"), []byte(err.Error()), 0600)
		t.Fatal(err)
	}
	defer syscall.CloseHandle(file)
	if err := os.WriteFile(os.Getenv("UPDATER_DLL_READY"), []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(os.Getenv("UPDATER_DLL_EXIT")); err == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestWindowsHelperReplacesMappedDLLAfterExit(t *testing.T) {
	root := t.TempDir()
	destination := "plugin.dll"
	destPath := filepath.Join(root, destination)
	loaded := copyCandidateDLL(t, root)

	ready := filepath.Join(root, "dll.ready")
	exit := filepath.Join(root, "dll.exit")
	errPath := filepath.Join(root, "dll.error")
	child := exec.Command(os.Args[0], "-test.run=^TestWindowsDLLLockSubprocess$")
	child.Env = append(os.Environ(),
		"UPDATER_DLL_PATH="+loaded,
		"UPDATER_DLL_READY="+ready,
		"UPDATER_DLL_EXIT="+exit,
		"UPDATER_DLL_ERROR="+errPath,
	)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.WriteFile(exit, []byte("exit"), 0600)
		_ = child.Wait()
	}()

	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if data, err := os.ReadFile(errPath); err == nil {
			t.Skipf("cannot load a temporary DLL on this host: %s", data)
		}
		if time.Now().After(deadline) {
			t.Fatal("DLL-holder process did not load the DLL")
		}
		time.Sleep(20 * time.Millisecond)
	}

	if err := installVerifiedFile(root, destination, []byte("direct")); err == nil {
		t.Fatal("direct replacement unexpectedly succeeded while the DLL was mapped")
	}
	if got, err := os.ReadFile(destPath); err != nil || string(got) != string(originalDLLBytes(t, loaded)) {
		t.Fatalf("live DLL changed after failed direct install: %q, %v", got, err)
	}

	payload := []byte("verified DLL replacement")
	stage := ".plugin.dll.updater-restart-0123456789abcdef01234567.tmp"
	if err := os.WriteFile(filepath.Join(root, stage), payload, 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	parentHandle, err := openInheritableProcessHandle(uint32(child.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(parentHandle)

	helper := exec.Command(os.Args[0], "-test.run=^TestWindowsHelperSubprocess$")
	helper.Env = append(os.Environ(),
		"UPDATER_HELPER=1",
		"UPDATER_PARENT_HANDLE="+strconv.FormatUint(uint64(parentHandle), 10),
		"UPDATER_ROOT="+root,
		"UPDATER_DESTINATION="+destination,
		"UPDATER_STAGED="+stage,
		"UPDATER_DIGEST="+hex.EncodeToString(digest[:]),
		"UPDATER_STATE_DIR="+filepath.Join(t.TempDir(), "state"),
		"UPDATER_MAX_TARGET_SIZE="+strconv.FormatInt(defaultMaxTargetSize, 10),
	)
	helper.SysProcAttr = &syscall.SysProcAttr{AdditionalInheritedHandles: []syscall.Handle{parentHandle}}
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(exit, []byte("exit"), 0600)
	if err := helper.Wait(); err != nil {
		t.Fatalf("restart helper failed: %v", err)
	}
	if err := child.Wait(); err != nil {
		t.Fatalf("DLL-holder process failed: %v", err)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("installed DLL contents = %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, stage)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("restart staging file remains: %v", err)
	}
}

func copyCandidateDLL(t *testing.T, dir string) string {
	t.Helper()
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		systemRoot = `C:\Windows`
	}
	for _, name := range []string{"msvcp140.dll", "vcruntime140.dll", "concrt140.dll"} {
		src := filepath.Join(systemRoot, "System32", name)
		data, err := os.ReadFile(src)
		if err != nil {
			continue
		}
		dst := filepath.Join(dir, name)
		if err := os.WriteFile(dst, data, 0600); err != nil {
			t.Fatal(err)
		}
		return dst
	}
	t.Skip("no suitable Windows DLL available to load from a temporary directory")
	return ""
}

func originalDLLBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
