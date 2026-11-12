//go:build windows

package main

import updater "github.com/flushwhy/updater3000"

func runHelper(args []string) error {
	return updater.RunWindowsInstallHelper(args)
}
