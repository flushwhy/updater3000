//go:build unix

package main

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestOpenRegularFileRejectsNamedPipe(t *testing.T) {
	for _, name := range []string{"config", "trusted root"} {
		path := filepath.Join(t.TempDir(), "input.fifo")
		if err := syscall.Mkfifo(path, 0600); err != nil {
			t.Fatal(err)
		}
		file, err := openRegularFile(path, name)
		if err == nil {
			_ = file.Close()
			t.Errorf("named pipe was accepted as a %s file", name)
		}
	}
}
