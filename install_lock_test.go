package updater

import (
	"errors"
	"os"
	"testing"
	"time"
)

func TestConcurrentInstallLockFailsCleanly(t *testing.T) {
	stateDir := t.TempDir()
	lockPath, err := installLockPath(stateDir, "app.exe")
	if err != nil {
		t.Fatal(err)
	}
	first, err := acquireInstallLock(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseInstallLock(first)

	errCh := make(chan error, 1)
	go func() {
		_, err := acquireInstallLock(lockPath)
		errCh <- err
	}()
	select {
	case err := <-errCh:
		if !errors.Is(err, errInstallInProgress) {
			t.Fatalf("second lock error = %v, want install already in progress", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("second lock acquisition did not fail promptly")
	}

	installRoot := t.TempDir()
	entries, err := os.ReadDir(installRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("lock contention created install artifacts: %v", entries)
	}
}
