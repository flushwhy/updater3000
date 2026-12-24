package updater

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

func (c *Client) InstallTarget(targetName, installRoot, destination string) error {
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
		if err := installVerifiedFile(installRoot, destination, data); err != nil {
			return fmt.Errorf("install %q: %w", destination, err)
		}
		return nil
	})
}

func installVerifiedFile(installRoot, destination string, data []byte) error {
	if err := validateDestination(destination); err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("refusing to install an empty target")
	}
	root, err := os.OpenRoot(installRoot)
	if err != nil {
		return fmt.Errorf("open installation root: %w", err)
	}
	defer root.Close()

	parent, base := path.Dir(destination), path.Base(destination)
	if parent != "." {
		if err := root.MkdirAll(parent, 0755); err != nil {
			return fmt.Errorf("create destination directory: %w", err)
		}
	}
	if err := recoverTransactions(root, parent, base); err != nil {
		return fmt.Errorf("recover previous installation: %w", err)
	}

	mode, hadOld := fs.FileMode(0755), false
	if info, err := root.Lstat(destination); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("destination exists and is not a regular file")
		}
		hadOld, mode = true, info.Mode().Perm()
		if mode == 0 {
			mode = 0755
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect destination: %w", err)
	}

	id, err := transactionID()
	if err != nil {
		return err
	}
	prefix := "." + base + ".updater-" + id
	stage, backup, journal := prefix+".tmp", prefix+".bak", prefix+".txn"
	stagePath, backupPath, journalPath := path.Join(parent, stage), path.Join(parent, backup), path.Join(parent, journal)

	tx := fileTransaction{destination: base, staged: stage, backup: backup, hadOld: hadOld}
	if err := writeTransactionJournal(root, parent, journal, tx); err != nil {
		return fmt.Errorf("write install journal: %w", err)
	}
	file, err := root.OpenFile(stagePath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		_ = root.Remove(journalPath)
		return fmt.Errorf("create staged file: %w", err)
	}
	n, writeErr := file.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = errors.New("short write while staging target")
	}
	if writeErr == nil {
		writeErr = file.Chmod(mode)
	}
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		_ = root.Remove(stagePath)
		_ = root.Remove(journalPath)
		return fmt.Errorf("write staged file: %w", writeErr)
	}
	if closeErr != nil {
		_ = root.Remove(stagePath)
		_ = root.Remove(journalPath)
		return fmt.Errorf("close staged file: %w", closeErr)
	}
	destPath := path.Join(parent, base)
	if hadOld {
		if err := root.Rename(destPath, backupPath); err != nil {
			_ = recoverTransactions(root, parent, base)
			return fmt.Errorf("preserve previous file: %w", err)
		}
		if err := syncDirectory(root, parent); err != nil {
			return fmt.Errorf("flush previous-file rename: %w", err)
		}
	}
	if err := root.Rename(stagePath, destPath); err != nil {
		if hadOld {
			if restoreErr := root.Rename(backupPath, destPath); restoreErr != nil {
				return fmt.Errorf("replace destination: %v (restore previous file: %w)", err, restoreErr)
			}
			_ = syncDirectory(root, parent)
		}
		_ = root.Remove(stagePath)
		_ = root.Remove(journalPath)
		return fmt.Errorf("replace destination: %w", err)
	}
	if err := syncDirectory(root, parent); err != nil {
		return fmt.Errorf("flush installed-file rename: %w", err)
	}
	if hadOld {
		if err := root.Remove(backupPath); err != nil {
			return fmt.Errorf("remove previous-file backup: %w", err)
		}
	}
	if err := syncDirectory(root, parent); err != nil {
		return fmt.Errorf("flush install cleanup: %w", err)
	}
	if err := root.Remove(journalPath); err != nil {
		return fmt.Errorf("remove install journal: %w", err)
	}
	return syncDirectory(root, parent)
}

func transactionID() (string, error) {
	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("create transaction ID: %w", err)
	}
	return hex.EncodeToString(random[:]), nil
}

func validateDestination(name string) error {
	if name == "" || strings.ContainsAny(name, "\\\x00<>:\"|?*") || path.IsAbs(name) || path.Clean(name) != name {
		return errors.New("destination must be a clean relative path using portable filename characters")
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return errors.New("destination contains an unsafe path component")
		}
		base := strings.ToUpper(strings.SplitN(part, ".", 2)[0])
		switch base {
		case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
			return errors.New("destination contains a reserved filename")
		}
		for _, r := range part {
			if r < 32 {
				return errors.New("destination contains a control character")
			}
		}
	}
	return nil
}
