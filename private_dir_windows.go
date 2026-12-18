//go:build windows

package updater

import (
	"fmt"

	"golang.org/x/sys/windows"
)

func enforcePrivateDirACL(path string) error {
	// Keep state_dir owner-only on NTFS (os.Chmod only toggles read-only on Windows).
	tok := windows.GetCurrentProcessToken()
	tu, err := tok.GetTokenUser()
	if err != nil {
		return fmt.Errorf("get current user SID: %w", err)
	}
	sid := tu.User.Sid.String()
	sddl := fmt.Sprintf("D:P(A;OICI;FA;;;%s)", sid)
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return fmt.Errorf("build state dir security descriptor: %w", err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return fmt.Errorf("read state dir DACL: %w", err)
	}
	if err := windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		dacl,
		nil,
	); err != nil {
		return fmt.Errorf("set owner-only ACL on %s: %w", path, err)
	}
	return nil
}
