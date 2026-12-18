//go:build windows

package updater

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestEnsurePrivateDirACL(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if err := ensurePrivateDir(dir); err != nil {
		t.Fatal(err)
	}
	sd, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	control, _, err := sd.Control()
	if err != nil {
		t.Fatal(err)
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		t.Fatal("state directory DACL is not protected from inherited parent ACLs")
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if dacl.AceCount != 1 {
		t.Fatalf("state directory DACL has %d ACEs, want one owner-only ACE", dacl.AceCount)
	}
}
