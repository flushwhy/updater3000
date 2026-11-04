package updater

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallVerifiedFileCreatesAndReplaces(t *testing.T) {
	root := t.TempDir()
	if err := installVerifiedFile(root, "runtime/engine.dll", []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := installVerifiedFile(root, "runtime/engine.dll", []byte("replacement")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "runtime", "engine.dll"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "replacement" {
		t.Fatalf("installed contents = %q", got)
	}
}

func TestInstallVerifiedFileRejectsUnsafeDestination(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"", "../outside.exe", "runtime/../../outside.exe", "/absolute.exe",
		"runtime\\engine.dll", "CON", "folder/NUL.txt", "trailing.",
	} {
		t.Run(name, func(t *testing.T) {
			if err := installVerifiedFile(root, name, []byte("payload")); err == nil {
				t.Fatalf("installVerifiedFile accepted %q", name)
			}
		})
	}
}

func TestInstallVerifiedFileRejectsNonRegularDestination(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "engine.dll"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := installVerifiedFile(root, "engine.dll", []byte("payload")); err == nil {
		t.Fatal("expected directory destination to be rejected")
	}
}

func TestInstallVerifiedFileRejectsSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "plugins")); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if err := installVerifiedFile(root, "plugins/evil.dll", []byte("payload")); err == nil {
		t.Fatal("expected symlink escape to be rejected")
	}
	if _, err := os.Stat(filepath.Join(outside, "evil.dll")); !os.IsNotExist(err) {
		t.Fatalf("outside file should not exist, stat error = %v", err)
	}
}

func TestInstallVerifiedFileRejectsEmptyPayload(t *testing.T) {
	if err := installVerifiedFile(t.TempDir(), "empty.dll", nil); err == nil {
		t.Fatal("expected empty payload to be rejected")
	}
}
