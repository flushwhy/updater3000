package updater

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

type fileTransaction struct {
	destination, staged, backup string
	hadOld                      bool
}

func writeTransactionJournal(root *os.Root, parent, name string, tx fileTransaction) error {
	data := fmt.Sprintf("%s\n%s\n%s\n%t\n", tx.destination, tx.staged, tx.backup, tx.hadOld)
	file, err := root.OpenFile(path.Join(parent, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := io.WriteString(file, data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		_ = root.Remove(path.Join(parent, name))
		return writeErr
	}
	if closeErr != nil {
		_ = root.Remove(path.Join(parent, name))
		return closeErr
	}
	return syncDirectory(root, parent)
}

func recoverTransactions(root *os.Root, parent, destination string) error {
	dir, err := root.Open(parent)
	if err != nil {
		return err
	}
	entries, err := dir.ReadDir(-1)
	_ = dir.Close()
	if err != nil {
		return err
	}
	prefix := "." + destination + ".updater-"
	restartPrefix := "." + destination + ".updater-restart-"
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			continue
		}
		if strings.HasPrefix(name, restartPrefix) && strings.HasSuffix(name, ".tmp") {
			// Recovery holds the per-destination lock; ignore in-use errors so an active helper keeps its file.
			if err := removeIfNotInUse(root, path.Join(parent, name)); err != nil {
				return fmt.Errorf("remove orphaned restart staging file %s: %w", name, err)
			}
			continue
		}
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".txn") {
			continue
		}
		if err := recoverTransaction(root, parent, name, destination); err != nil {
			return fmt.Errorf("%s (journal %s): %w", name, path.Join(parent, name), err)
		}
	}
	return nil
}

func recoverTransaction(root *os.Root, parent, journal, destination string) error {
	file, err := root.Open(path.Join(parent, journal))
	if err != nil {
		return err
	}
	data, readErr := io.ReadAll(io.LimitReader(file, 1025))
	closeErr := file.Close()
	if readErr != nil {
		return readErr
	}
	if closeErr != nil {
		return closeErr
	}
	if len(data) > 1024 {
		return errors.New("journal is too large")
	}
	fields := strings.Split(string(data), "\n")
	if len(fields) != 5 || fields[4] != "" || fields[0] != destination || (fields[3] != "true" && fields[3] != "false") {
		return errors.New("invalid install journal")
	}
	prefix := "." + destination + ".updater-"
	if !validTransactionName(fields[1], prefix, ".tmp") || !validTransactionName(fields[2], prefix, ".bak") ||
		strings.TrimSuffix(journal, ".txn") != strings.TrimSuffix(fields[1], ".tmp") ||
		strings.TrimSuffix(fields[2], ".bak") != strings.TrimSuffix(fields[1], ".tmp") {
		return errors.New("journal contains invalid staging paths")
	}
	destPath, stagePath := path.Join(parent, destination), path.Join(parent, fields[1])
	backupPath, journalPath := path.Join(parent, fields[2]), path.Join(parent, journal)
	stageExists, err := fileExists(root, stagePath)
	if err != nil {
		return err
	}
	backupExists, err := fileExists(root, backupPath)
	if err != nil {
		return err
	}
	destExists, err := fileExists(root, destPath)
	if err != nil {
		return err
	}
	hadOld := fields[3] == "true"

	switch {
	case stageExists && backupExists:
		if destExists {
			return fmt.Errorf("ambiguous transaction: destination and backup both exist; remove journal %s after confirming which copy is correct", path.Join(parent, journal))
		}
		if err := root.Rename(backupPath, destPath); err != nil {
			return fmt.Errorf("restore previous file: %w", err)
		}
		if err := root.Remove(stagePath); err != nil {
			return err
		}
	case stageExists:
		if hadOld && !destExists {
			return errors.New("previous file and backup are both missing")
		}
		if err := root.Remove(stagePath); err != nil {
			return err
		}
	case backupExists:
		if destExists {
			if err := root.Remove(backupPath); err != nil {
				return fmt.Errorf("remove committed backup: %w", err)
			}
		} else if hadOld {
			if err := root.Rename(backupPath, destPath); err != nil {
				return fmt.Errorf("restore previous file: %w", err)
			}
		} else if err := root.Remove(backupPath); err != nil {
			return err
		}
	case !destExists && hadOld:
		return errors.New("previous file is missing and no backup is available")
	}
	if err := root.Remove(journalPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return syncDirectory(root, parent)
}

func validTransactionName(name, prefix, suffix string) bool {
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return false
	}
	id := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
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

func fileExists(root *os.Root, name string) (bool, error) {
	_, err := root.Lstat(name)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}
