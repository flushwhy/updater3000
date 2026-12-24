package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	updater "github.com/flushwhy/updater3000"
)

func TestRunVersion(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	code := run([]string{"version"})
	_ = w.Close()
	os.Stdout = old
	if code != 0 {
		t.Fatalf("run(version) = %d, want 0", code)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	if got := buf.String(); got != version+"\n" {
		t.Fatalf("version output = %q", got)
	}
}

func TestValidateRequestRequiresExactlyOneTargetSelector(t *testing.T) {
	base := request{
		MetadataURL: "https://updates.example.com/metadata",
		TrustedRoot: "root.json",
		StateDir:    "state",
		InstallRoot: "app",
		Destination: "app.exe",
	}
	if err := validateRequest(base); err == nil {
		t.Fatal("expected missing target selector to fail")
	}
	base.TargetName = "windows/amd64/app.exe"
	base.TargetQuery = &updater.TargetQuery{
		Product:      "app",
		Channel:      "stable",
		Version:      "1.0.0",
		Platform:     "windows",
		Architecture: "amd64",
	}
	if err := validateRequest(base); err == nil {
		t.Fatal("expected conflicting target selectors to fail")
	}
	base.TargetQuery = nil
	if err := validateRequest(base); err != nil {
		t.Fatalf("valid target name rejected: %v", err)
	}
}

func TestValidateRequestRequiresCompleteTargetQuery(t *testing.T) {
	req := request{
		MetadataURL: "https://updates.example.com/metadata",
		TrustedRoot: "root.json",
		StateDir:    "state",
		InstallRoot: "app",
		Destination: "app.exe",
		TargetQuery: &updater.TargetQuery{Product: "app"},
	}
	err := validateRequest(req)
	if err == nil || !strings.Contains(err.Error(), "target_query requires") {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestRequireRegularFileRejectsPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()

	for _, name := range []string{"config", "trusted root"} {
		if err := requireRegularFile(reader, name); err == nil {
			t.Errorf("pipe was accepted as a %s file", name)
		}
	}
}

func TestRequireRegularFileAcceptsRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trusted-root.json")
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	if err := requireRegularFile(file, "trusted root"); err != nil {
		t.Fatalf("regular file rejected: %v", err)
	}
}
