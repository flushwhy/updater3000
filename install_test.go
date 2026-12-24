package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallVerifiedFileCreatesAndReplaces(t *testing.T) {
	root := t.TempDir()
	for _, payload := range []string{"first", "replacement"} {
		if err := installVerifiedFile(root, "runtime/engine.dll", []byte(payload)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(filepath.Join(root, "runtime", "engine.dll"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "replacement" {
		t.Fatalf("installed contents = %q", got)
	}
	entries, err := os.ReadDir(filepath.Join(root, "runtime"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "engine.dll" {
		t.Fatalf("transaction artifacts remain: %v", entries)
	}
}

func TestInstallVerifiedFileRejectsUnsafeDestination(t *testing.T) {
	for _, name := range []string{"", "../outside.exe", "runtime/../../outside.exe", "/absolute.exe", "runtime\\engine.dll", "CON", "folder/NUL.txt", "trailing."} {
		t.Run(name, func(t *testing.T) {
			if err := installVerifiedFile(t.TempDir(), name, []byte("payload")); err == nil {
				t.Fatalf("accepted %q", name)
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
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "plugins")); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if err := installVerifiedFile(root, "plugins/evil.dll", []byte("payload")); err == nil {
		t.Fatal("expected symlink escape to be rejected")
	}
	if _, err := os.Stat(filepath.Join(outside, "evil.dll")); !os.IsNotExist(err) {
		t.Fatalf("outside file should not exist: %v", err)
	}
}

func TestInstallVerifiedFileRejectsEmptyPayload(t *testing.T) {
	if err := installVerifiedFile(t.TempDir(), "empty.dll", nil); err == nil {
		t.Fatal("expected empty payload to be rejected")
	}
}

func writeTestTransaction(t *testing.T, rootPath string) (*os.Root, string, string, string) {
	t.Helper()
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		t.Fatal(err)
	}
	stage := ".app.exe.updater-0123456789abcdef01234567.tmp"
	backup := ".app.exe.updater-0123456789abcdef01234567.bak"
	journal := ".app.exe.updater-0123456789abcdef01234567.txn"
	tx := fileTransaction{destination: "app.exe", staged: stage, backup: backup, hadOld: true}
	if err := writeTransactionJournal(root, ".", journal, tx); err != nil {
		root.Close()
		t.Fatal(err)
	}
	return root, stage, backup, journal
}

func TestRecoverInterruptedReplacementRestoresOldFile(t *testing.T) {
	dir := t.TempDir()
	stage := ".app.exe.updater-0123456789abcdef01234567.tmp"
	backup := ".app.exe.updater-0123456789abcdef01234567.bak"
	if err := os.WriteFile(filepath.Join(dir, backup), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, stage), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	root, stage, backup, journal := writeTestTransaction(t, dir)
	defer root.Close()
	if err := recoverTransactions(root, ".", "app.exe"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "app.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old" {
		t.Fatalf("recovered file = %q", got)
	}
	for _, name := range []string{stage, backup, journal} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatalf("artifact %s remains: %v", name, err)
		}
	}
}

func TestRecoverCommittedReplacementKeepsNewFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.exe"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	backup := ".app.exe.updater-0123456789abcdef01234567.bak"
	if err := os.WriteFile(filepath.Join(dir, backup), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	root, _, _, _ := writeTestTransaction(t, dir)
	defer root.Close()
	if err := recoverTransactions(root, ".", "app.exe"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "app.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Fatalf("recovered file = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, backup)); !os.IsNotExist(err) {
		t.Fatalf("backup remains: %v", err)
	}
}

func TestRecoverBeforeOldFileMoveKeepsOldFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.exe"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	stage := ".app.exe.updater-0123456789abcdef01234567.tmp"
	if err := os.WriteFile(filepath.Join(dir, stage), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	root, _, _, _ := writeTestTransaction(t, dir)
	defer root.Close()
	if err := recoverTransactions(root, ".", "app.exe"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "app.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old" {
		t.Fatalf("recovered file = %q", got)
	}
}

func TestRecoverRejectsJournalWithEscapingPaths(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.tmp")
	if err := os.WriteFile(outside, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	journal := ".app.exe.updater-0123456789abcdef01234567.txn"
	data := "app.exe\n../outside.tmp\n.app.exe.updater-0123456789abcdef01234567.bak\ntrue\n"
	if err := os.WriteFile(filepath.Join(dir, journal), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := recoverTransactions(root, ".", "app.exe"); err == nil {
		t.Fatal("expected journal path traversal to be rejected")
	}
	got, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep" {
		t.Fatalf("outside file changed: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, journal)); err != nil {
		t.Fatalf("invalid journal should remain for manual recovery: %v", err)
	}
}

func TestRecoverRejectsAmbiguousTransaction(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"app.exe": "unexpected",
		".app.exe.updater-0123456789abcdef01234567.tmp": "new",
		".app.exe.updater-0123456789abcdef01234567.bak": "old",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, _, _, _ := writeTestTransaction(t, dir)
	defer root.Close()
	if err := recoverTransactions(root, ".", "app.exe"); err == nil {
		t.Fatal("expected ambiguous transaction to fail closed")
	}
}

func TestRecoverJournalCreatedBeforeStaging(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	stage := ".new.exe.updater-0123456789abcdef01234567.tmp"
	backup := ".new.exe.updater-0123456789abcdef01234567.bak"
	journal := ".new.exe.updater-0123456789abcdef01234567.txn"
	tx := fileTransaction{destination: "new.exe", staged: stage, backup: backup, hadOld: false}
	if err := writeTransactionJournal(root, ".", journal, tx); err != nil {
		t.Fatal(err)
	}
	if err := recoverTransactions(root, ".", "new.exe"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, journal)); !os.IsNotExist(err) {
		t.Fatalf("journal remains: %v", err)
	}
}

func TestApplyStagedTargetVerifiesAndInstalls(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("verified update")
	stage := ".app.exe.updater-restart-0123456789abcdef01234567.tmp"
	if err := os.WriteFile(filepath.Join(dir, stage), payload, 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	if err := ApplyStagedTarget(dir, "app.exe", stage, hex.EncodeToString(digest[:]), t.TempDir()); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "app.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("installed payload = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, stage)); !os.IsNotExist(err) {
		t.Fatalf("staged payload remains: %v", err)
	}
}

func TestApplyStagedTargetRejectsChangedPayload(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.exe"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	stage := ".app.exe.updater-restart-0123456789abcdef01234567.tmp"
	if err := os.WriteFile(filepath.Join(dir, stage), []byte("modified"), 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("original"))
	if err := ApplyStagedTarget(dir, "app.exe", stage, hex.EncodeToString(digest[:]), t.TempDir()); err == nil {
		t.Fatal("expected modified staged payload to be rejected")
	}
	got, err := os.ReadFile(filepath.Join(dir, "app.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old" {
		t.Fatalf("live file changed after digest failure: %q", got)
	}
}

func TestRecoverCommittedFirstInstallKeepsNewFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "new.exe"), []byte("installed"), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	stage := ".new.exe.updater-0123456789abcdef01234567.tmp"
	backup := ".new.exe.updater-0123456789abcdef01234567.bak"
	journal := ".new.exe.updater-0123456789abcdef01234567.txn"
	tx := fileTransaction{destination: "new.exe", staged: stage, backup: backup, hadOld: false}
	if err := writeTransactionJournal(root, ".", journal, tx); err != nil {
		t.Fatal(err)
	}

	if err := recoverTransactions(root, ".", "new.exe"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "new.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "installed" {
		t.Fatalf("recovered file = %q, want installed payload", got)
	}
	if _, err := os.Stat(filepath.Join(dir, journal)); !os.IsNotExist(err) {
		t.Fatalf("journal remains: %v", err)
	}
}

func TestRecoverMissingPreviousFileFailsClosed(t *testing.T) {
	dir := t.TempDir()
	root, _, _, journal := writeTestTransaction(t, dir)
	defer root.Close()

	if err := recoverTransactions(root, ".", "app.exe"); err == nil {
		t.Fatal("expected recovery to fail when the previous file and backup are both missing")
	}
	if _, err := os.Stat(filepath.Join(dir, journal)); err != nil {
		t.Fatalf("journal should remain for manual recovery: %v", err)
	}
}
func TestRecoverRemovesOrphanedRestartStagingFiles(t *testing.T) {
	dir := t.TempDir()
	orphan := ".app.exe.updater-restart-0123456789abcdef01234567.tmp"
	keep := "unrelated.txt"
	for name, data := range map[string]string{orphan: "staged", keep: "keep"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := recoverTransactions(root, ".", "app.exe"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, orphan)); !os.IsNotExist(err) {
		t.Fatalf("orphaned restart staging file remains: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, keep)); err != nil || string(got) != "keep" {
		t.Fatalf("unrelated file changed: %q, %v", got, err)
	}
}

func TestApplyStagedTargetUsesConfiguredSizeLimit(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("payload larger than configured limit")
	stage := ".app.exe.updater-restart-0123456789abcdef01234567.tmp"
	if err := os.WriteFile(filepath.Join(dir, stage), payload, 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	err := withInstallLock(t.TempDir(), dir, "app.exe", func() error {
		return applyStagedTargetLocked(dir, "app.exe", stage, hex.EncodeToString(digest[:]), int64(len(payload)-1))
	})
	if err == nil {
		t.Fatal("staged payload larger than configured limit was accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, "app.exe")); !os.IsNotExist(err) {
		t.Fatalf("oversized payload was installed: %v", err)
	}
}
