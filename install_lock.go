package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var errInstallInProgress = errors.New("install already in progress for destination")

func installLockPath(stateDir, installRoot, destination string) (string, error) {
	if strings.TrimSpace(stateDir) == "" {
		return "", errors.New("state directory is required for install locking")
	}
	root, err := filepath.Abs(installRoot)
	if err != nil {
		return "", fmt.Errorf("resolve installation root for lock: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	key := root + "\x00" + destination
	sum := sha256.Sum256([]byte(key))
	name := hex.EncodeToString(sum[:8]) + "-" + sanitizeLockName(destination)
	dir := filepath.Join(stateDir, "locks")
	if err := ensurePrivateDir(dir); err != nil {
		return "", fmt.Errorf("create install lock directory: %w", err)
	}
	return filepath.Join(dir, name+".lock"), nil
}

func sanitizeLockName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	s := b.String()
	if s == "" {
		s = "target"
	}
	if len(s) > 48 {
		s = s[len(s)-48:]
	}
	return s
}

func withInstallLock(stateDir, installRoot, destination string, fn func() error) error {
	lockPath, err := installLockPath(stateDir, installRoot, destination)
	if err != nil {
		return err
	}
	f, err := acquireInstallLock(lockPath)
	if err != nil {
		return err
	}
	defer releaseInstallLock(f)
	return fn()
}

func acquireInstallLock(lockPath string) (*os.File, error) {
	const attempts = 50
	for i := 0; i < attempts; i++ {
		f, err := os.OpenFile(lockPath, os.O_RDWR|os.O_CREATE, 0600)
		if err != nil {
			return nil, fmt.Errorf("open install lock: %w", err)
		}
		locked, err := tryLockFile(f)
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("lock install: %w", err)
		}
		if locked {
			_ = f.Truncate(0)
			_, _ = f.WriteAt([]byte(fmt.Sprintf("pid=%d\n", os.Getpid())), 0)
			return f, nil
		}
		_ = f.Close()
		time.Sleep(20 * time.Millisecond)
	}
	return nil, fmt.Errorf("%w: %s", errInstallInProgress, lockPath)
}
