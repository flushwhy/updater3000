package updater

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

func (c *Client) InstallTargetAfterExit(targetName, installRoot, destination, helperPath string) error {
	return c.InstallTargetAfterProcessExit(targetName, installRoot, destination, helperPath, os.Getpid())
}

// InstallTargetAfterProcessExit stages a verified target and starts this updater
// executable in helper mode after parentPID exits.
func (c *Client) InstallTargetAfterProcessExit(targetName, installRoot, destination, helperPath string, parentPID int) error {
	if parentPID <= 0 {
		return errors.New("parent process ID must be positive")
	}
	if err := validateDestination(destination); err != nil {
		return err
	}
	data, err := c.DownloadTarget(targetName)
	if err != nil {
		return err
	}
	return withInstallLock(c.stateDir, installRoot, destination, func() error {
		c.installMu.Lock()
		defer c.installMu.Unlock()
		return scheduleInstallAfterExit(installRoot, destination, helperPath, data, parentPID, c.stateDir, c.maxTargetSize)
	})
}

// ApplyStagedTarget is the helper's final verification and installation entry point.
func ApplyStagedTarget(installRoot, destination, stagedPath, expectedSHA256, stateDir string) error {
	if err := validateDestination(destination); err != nil {
		return err
	}
	return withInstallLock(stateDir, installRoot, destination, func() error {
		return applyStagedTargetLocked(installRoot, destination, stagedPath, expectedSHA256, defaultMaxTargetSize)
	})
}

func applyStagedTargetLocked(installRoot, destination, stagedPath, expectedSHA256 string, maxTargetSize int64) error {
	if maxTargetSize <= 0 {
		maxTargetSize = defaultMaxTargetSize
	}
	if err := validateDestination(destination); err != nil {
		return err
	}
	if err := validateDestination(stagedPath); err != nil {
		return err
	}
	if path.Dir(destination) != path.Dir(stagedPath) || !validRestartStageName(path.Base(destination), path.Base(stagedPath)) {
		return errors.New("staged target must be a generated sibling of the destination")
	}
	expected, err := hex.DecodeString(expectedSHA256)
	if err != nil || len(expected) != sha256.Size {
		return errors.New("invalid staged target digest")
	}

	root, err := os.OpenRoot(installRoot)
	if err != nil {
		return fmt.Errorf("open installation root: %w", err)
	}
	defer root.Close()
	info, err := root.Lstat(stagedPath)
	if err != nil {
		return fmt.Errorf("inspect staged target: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxTargetSize {
		_ = root.Remove(stagedPath)
		return errors.New("staged target has an invalid file type or size")
	}
	file, err := root.Open(stagedPath)
	if err != nil {
		return err
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maxTargetSize+1))
	closeErr := file.Close()
	if readErr != nil {
		return readErr
	}
	if closeErr != nil {
		return closeErr
	}
	if len(data) == 0 || int64(len(data)) > maxTargetSize {
		_ = root.Remove(stagedPath)
		return errors.New("staged target exceeds size limit")
	}
	actual := sha256.Sum256(data)
	if subtle.ConstantTimeCompare(actual[:], expected) != 1 {
		_ = root.Remove(stagedPath)
		return errors.New("staged target digest does not match")
	}
	if err := installVerifiedFile(installRoot, destination, data); err != nil {
		return err
	}
	if err := root.Remove(stagedPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove helper staging file: %w", err)
	}
	return nil
}

func validRestartStageName(destination, staged string) bool {
	prefix := "." + destination + ".updater-restart-"
	if !strings.HasPrefix(staged, prefix) || !strings.HasSuffix(staged, ".tmp") {
		return false
	}
	id := strings.TrimSuffix(strings.TrimPrefix(staged, prefix), ".tmp")
	if len(id) != 24 {
		return false
	}
	for _, r := range id {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}
