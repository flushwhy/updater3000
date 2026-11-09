//go:build !windows

package main

import "fmt"

func runHelper([]string) error {
	return fmt.Errorf("internal install helper is only supported on Windows")
}
