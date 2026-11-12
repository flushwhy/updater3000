package updater

import (
	"encoding/json"
	"testing"

	"github.com/theupdateframework/go-tuf/v2/metadata"
)

func customTarget(product, channel, version, platform, architecture string) *metadata.TargetFiles {
	data, _ := json.Marshal(targetCustom{
		Product:      product,
		Channel:      channel,
		Version:      version,
		Platform:     platform,
		Architecture: architecture,
	})
	raw := json.RawMessage(data)
	return &metadata.TargetFiles{Custom: &raw}
}

func TestSelectTarget(t *testing.T) {
	targets := map[string]*metadata.TargetFiles{
		"windows/app.exe":  customTarget("my-app", "stable", "1.2.3", "windows", "amd64"),
		"linux/app":        customTarget("my-app", "stable", "1.2.3", "linux", "amd64"),
		"windows/beta.exe": customTarget("my-app", "beta", "1.3.0", "windows", "amd64"),
	}
	query := TargetQuery{
		Product:      "my-app",
		Channel:      "stable",
		Version:      "1.2.3",
		Platform:     "windows",
		Architecture: "amd64",
	}
	got, err := selectTarget(targets, query)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "windows/app.exe" || got.Version != "1.2.3" {
		t.Fatalf("selected target = %+v", got)
	}
}

func TestSelectTargetRejectsMissingAndAmbiguousMatches(t *testing.T) {
	query := TargetQuery{
		Product:      "my-app",
		Channel:      "stable",
		Version:      "1.2.3",
		Platform:     "windows",
		Architecture: "amd64",
	}
	target := customTarget("my-app", "stable", "1.2.3", "windows", "amd64")

	if _, err := selectTarget(map[string]*metadata.TargetFiles{"one": target}, TargetQuery{
		Product:      "other",
		Channel:      query.Channel,
		Version:      query.Version,
		Platform:     query.Platform,
		Architecture: query.Architecture,
	}); err == nil {
		t.Fatal("expected missing target error")
	}
	if _, err := selectTarget(map[string]*metadata.TargetFiles{"one": target, "two": target}, query); err == nil {
		t.Fatal("expected ambiguous target error")
	}
}

func TestSelectTargetRejectsMalformedCustomMetadata(t *testing.T) {
	raw := json.RawMessage(`{"product":`)
	target := &metadata.TargetFiles{Custom: &raw}
	query := TargetQuery{
		Product:      "my-app",
		Channel:      "stable",
		Version:      "1.2.3",
		Platform:     "windows",
		Architecture: "amd64",
	}
	if _, err := selectTarget(map[string]*metadata.TargetFiles{"app.exe": target}, query); err == nil {
		t.Fatal("expected malformed custom metadata error")
	}
}

func TestValidateTargetQuery(t *testing.T) {
	query := TargetQuery{
		Product:      "my-app",
		Channel:      "stable",
		Version:      "1.2.3",
		Platform:     "windows",
		Architecture: "amd64",
	}
	if err := validateTargetQuery(query); err != nil {
		t.Fatal(err)
	}
	query.Version = " "
	if err := validateTargetQuery(query); err == nil {
		t.Fatal("expected required version error")
	}
}
