//go:build windows

package main

import (
	"fmt"
	"os"

	updater "github.com/flushwhy/updater3000"
)

func main() {
	if err := updater.RunWindowsInstallHelper(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
