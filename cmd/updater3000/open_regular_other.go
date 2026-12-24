//go:build !unix && !windows

package main

import (
	"fmt"
	"os"
)

func openRegularFile(filename, name string) (*os.File, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}
	if err := requireRegularFile(file, name); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}
