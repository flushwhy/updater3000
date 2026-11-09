package main

import (
	"strings"
	"testing"

	updater "github.com/flushwhy/updater3000"
)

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
