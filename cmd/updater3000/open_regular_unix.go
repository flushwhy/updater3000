//go:build unix

package main

import (
	"fmt"
	"os"
	"syscall"
)

func openRegularFile(filename, name string) (*os.File, error) {
	file, err := os.OpenFile(filename, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}
	if err := requireRegularFile(file, name); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}
