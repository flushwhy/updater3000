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

// InstallTarget downloads and authenticates targetName, then replaces
// destination relative to installRoot. The live file is not touched until
// the complete target has passed TUF verification and has been written to a
// temporary file in the destination directory.
func (c *Client) InstallTarget(targetName, installRoot, destination string) error {
	c.installMu.Lock()
	defer c.installMu.Unlock()

	if err := validateDestination(destination); err != nil {
		return err
	}
	data, err := c.DownloadTarget(targetName)
	if err != nil {
		return err
	}
	if err := installVerifiedFile(installRoot, destination, data); err != nil {
		return fmt.Errorf("install %q: %w", destination, err)
	}
	return nil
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

	parent := path.Dir(destination)
	if parent != "." {
		if err := root.MkdirAll(parent, 0755); err != nil {
			return fmt.Errorf("create destination directory: %w", err)
		}
	}

	mode := fs.FileMode(0755)
	if info, err := root.Lstat(destination); err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("destination exists and is not a regular file")
		}
		mode = info.Mode().Perm()
		if mode == 0 {
			mode = 0755
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect destination: %w", err)
	}

	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return fmt.Errorf("create staging name: %w", err)
	}
	tempName := path.Join(parent, "."+path.Base(destination)+".updater-"+hex.EncodeToString(random[:])+".tmp")
	file, err := root.OpenFile(tempName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create staged file: %w", err)
	}
	keep := false
	defer func() {
		file.Close()
		if !keep {
			_ = root.Remove(tempName)
		}
	}()

	n, err := file.Write(data)
	if err != nil {
		return fmt.Errorf("write staged file: %w", err)
	}
	if n != len(data) {
		return errors.New("short write while staging target")
	}
	if err := file.Chmod(mode); err != nil {
		return fmt.Errorf("set staged file permissions: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("flush staged file: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close staged file: %w", err)
	}
	if err := root.Rename(tempName, destination); err != nil {
		return fmt.Errorf("replace destination: %w", err)
	}
	keep = true
	return nil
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
