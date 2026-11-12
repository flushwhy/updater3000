package updater

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sigstore/sigstore/pkg/signature"
	"github.com/theupdateframework/go-tuf/v2/metadata"
)

type testRepository struct {
	root         []byte
	metadata     map[string][]byte
	target       []byte
	timestampKey ed25519.PrivateKey
}

func newTestRepository(t *testing.T, targetName string, target []byte, custom ...json.RawMessage) *testRepository {
	return newTestRepositoryWithTimestampExpiry(t, targetName, target, time.Now().UTC().Add(24*time.Hour), custom...)
}

func newTestRepositoryWithTimestampExpiry(t *testing.T, targetName string, target []byte, timestampExpiry time.Time, custom ...json.RawMessage) *testRepository {
	t.Helper()
	expires := time.Now().UTC().Add(24 * time.Hour)

	rootKey, rootPublic := newTestKey(t)
	nextRootKey, nextRootPublic := newTestKey(t)
	targetKey, targetPublic := newTestKey(t)
	snapshotKey, snapshotPublic := newTestKey(t)
	timestampKey, timestampPublic := newTestKey(t)

	root1 := metadata.Root(expires)
	addRoleKey(t, root1, metadata.ROOT, rootPublic)
	addRoleKey(t, root1, metadata.TARGETS, targetPublic)
	addRoleKey(t, root1, metadata.SNAPSHOT, snapshotPublic)
	addRoleKey(t, root1, metadata.TIMESTAMP, timestampPublic)
	signMetadata(t, root1, rootKey)
	rootBytes, err := root1.ToBytes(false)
	if err != nil {
		t.Fatal(err)
	}

	root2 := metadata.Root(expires)
	root2.Signed.Version = 2
	addRoleKey(t, root2, metadata.ROOT, nextRootPublic)
	addRoleKey(t, root2, metadata.TARGETS, targetPublic)
	addRoleKey(t, root2, metadata.SNAPSHOT, snapshotPublic)
	addRoleKey(t, root2, metadata.TIMESTAMP, timestampPublic)
	signMetadata(t, root2, rootKey)
	signMetadata(t, root2, nextRootKey)
	root2Bytes, err := root2.ToBytes(false)
	if err != nil {
		t.Fatal(err)
	}

	sum := sha256.Sum256(target)
	targets := metadata.Targets(expires)
	targetInfo := &metadata.TargetFiles{
		Length: int64(len(target)),
		Hashes: metadata.Hashes{"sha256": metadata.HexBytes(sum[:])},
	}
	if len(custom) > 0 {
		targetInfo.Custom = &custom[0]
	}
	targets.Signed.Targets[targetName] = targetInfo
	signMetadata(t, targets, targetKey)
	targetsBytes, err := targets.ToBytes(false)
	if err != nil {
		t.Fatal(err)
	}

	snapshot := metadata.Snapshot(expires)
	snapshot.Signed.Meta["targets.json"] = metadataFile(1, targetsBytes)
	signMetadata(t, snapshot, snapshotKey)
	snapshotBytes, err := snapshot.ToBytes(false)
	if err != nil {
		t.Fatal(err)
	}

	timestamp := metadata.Timestamp(timestampExpiry)
	timestamp.Signed.Meta["snapshot.json"] = metadataFile(1, snapshotBytes)
	signMetadata(t, timestamp, timestampKey)
	timestampBytes, err := timestamp.ToBytes(false)
	if err != nil {
		t.Fatal(err)
	}

	return &testRepository{
		root: rootBytes,
		metadata: map[string][]byte{
			"2.root.json":     root2Bytes,
			"timestamp.json":  timestampBytes,
			"snapshot.json":   snapshotBytes,
			"1.snapshot.json": snapshotBytes,
			"targets.json":    targetsBytes,
			"1.targets.json":  targetsBytes,
		},
		target:       target,
		timestampKey: timestampKey,
	}
}

func (r *testRepository) setTimestampVersion(t *testing.T, version int64) {
	t.Helper()
	timestamp := metadata.Timestamp(time.Now().UTC().Add(24 * time.Hour))
	timestamp.Signed.Version = version
	timestamp.Signed.Meta["snapshot.json"] = metadataFile(1, r.metadata["snapshot.json"])
	signMetadata(t, timestamp, r.timestampKey)
	data, err := timestamp.ToBytes(false)
	if err != nil {
		t.Fatal(err)
	}
	r.metadata["timestamp.json"] = data
}

func newTestKey(t *testing.T) (ed25519.PrivateKey, *metadata.Key) {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := metadata.KeyFromPublicKey(privateKey.Public())
	if err != nil {
		t.Fatal(err)
	}
	return privateKey, publicKey
}

func addRoleKey(t *testing.T, root *metadata.Metadata[metadata.RootType], role string, key *metadata.Key) {
	t.Helper()
	if err := root.Signed.AddKey(key, role); err != nil {
		t.Fatal(err)
	}
}

func signMetadata[T metadata.Roles](t *testing.T, value *metadata.Metadata[T], key ed25519.PrivateKey) {
	t.Helper()
	signer, err := signature.LoadSigner(key, crypto.Hash(0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := value.Sign(signer); err != nil {
		t.Fatal(err)
	}
}

func metadataFile(version int64, data []byte) *metadata.MetaFiles {
	sum := sha256.Sum256(data)
	return &metadata.MetaFiles{
		Version: version,
		Length:  int64(len(data)),
		Hashes:  metadata.Hashes{"sha256": metadata.HexBytes(sum[:])},
	}
}

func (r *testRepository) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if strings.HasPrefix(req.URL.Path, "/metadata/") {
		name := path.Base(req.URL.Path)
		if data, ok := r.metadata[name]; ok {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(data)
			return
		}
		http.NotFound(w, req)
		return
	}
	if strings.HasPrefix(req.URL.Path, "/targets/") {
		_, _ = w.Write(r.target)
		return
	}
	http.NotFound(w, req)
}

func testClient(t *testing.T, repo *testRepository) (*Client, string, func()) {
	t.Helper()
	server := httptest.NewTLSServer(repo)
	stateDir := t.TempDir()
	client, err := newClient(Config{
		MetadataURL: server.URL + "/metadata",
		TargetsURL:  server.URL + "/targets",
		TrustedRoot: repo.root,
		StateDir:    stateDir,
	}, server.Client().Transport)
	if err != nil {
		server.Close()
		t.Fatal(err)
	}
	return client, stateDir, server.Close
}

func TestTUFRejectsExpiredTimestampBeforeReplacingLiveFile(t *testing.T) {
	const targetName = "windows/x86_64/MyApp.exe"
	repo := newTestRepositoryWithTimestampExpiry(t, targetName, []byte("untrusted update"), time.Now().UTC().Add(-time.Hour))
	client, _, closeServer := testClient(t, repo)
	defer closeServer()

	installRoot := t.TempDir()
	destination := filepath.Join(installRoot, "MyApp.exe")
	if err := os.WriteFile(destination, []byte("previous version"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := client.InstallTarget(targetName, installRoot, "MyApp.exe"); err == nil {
		t.Fatal("expected expired timestamp metadata to be rejected")
	}
	got, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "previous version" {
		t.Fatalf("live file changed after expired metadata: %q", got)
	}
}

func TestTUFRejectsTimestampRollbackAcrossClients(t *testing.T) {
	const targetName = "windows/x86_64/MyApp.exe"
	repo := newTestRepository(t, targetName, []byte("trusted payload"))
	repo.setTimestampVersion(t, 2)

	server := httptest.NewTLSServer(repo)
	defer server.Close()
	stateDir := t.TempDir()
	config := Config{
		MetadataURL: server.URL + "/metadata",
		TargetsURL:  server.URL + "/targets",
		TrustedRoot: repo.root,
		StateDir:    stateDir,
	}

	client, err := newClient(config, server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.DownloadTarget(targetName); err != nil {
		t.Fatalf("initial refresh failed: %v", err)
	}

	repo.setTimestampVersion(t, 1)
	client, err = newClient(config, server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.DownloadTarget(targetName); err == nil {
		t.Fatal("expected older timestamp metadata to be rejected")
	}
}

func TestTUFRootRotationAndVerifiedInstall(t *testing.T) {
	const targetName = "windows/x86_64/MyApp.exe"
	repo := newTestRepository(t, targetName, []byte("trusted payload"))
	client, stateDir, closeServer := testClient(t, repo)
	defer closeServer()

	installRoot := t.TempDir()
	if err := client.InstallTarget(targetName, installRoot, "MyApp.exe"); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(installRoot, "MyApp.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "trusted payload" {
		t.Fatalf("installed content = %q", got)
	}

	rootBytes, err := os.ReadFile(filepath.Join(stateDir, "metadata", "root.json"))
	if err != nil {
		t.Fatal(err)
	}
	var trustedRoot metadata.Metadata[metadata.RootType]
	if _, err := trustedRoot.FromBytes(rootBytes); err != nil {
		t.Fatal(err)
	}
	if trustedRoot.Signed.Version != 2 {
		t.Fatalf("trusted root version = %d, want 2", trustedRoot.Signed.Version)
	}
}

func TestTUFRejectsTamperedTargetBeforeReplacingLiveFile(t *testing.T) {
	const targetName = "linux/x86_64/libengine.so"
	repo := newTestRepository(t, targetName, []byte("trusted payload"))
	repo.target = []byte("changed payload")
	client, _, closeServer := testClient(t, repo)
	defer closeServer()

	installRoot := t.TempDir()
	destination := filepath.Join(installRoot, "libengine.so")
	if err := os.WriteFile(destination, []byte("previous version"), 0755); err != nil {
		t.Fatal(err)
	}

	err := client.InstallTarget(targetName, installRoot, "libengine.so")
	if err == nil {
		t.Fatal("expected TUF to reject the tampered target")
	}
	got, readErr := os.ReadFile(destination)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != "previous version" {
		t.Fatalf("live file changed after failed verification: %q", got)
	}
}

func TestFindTargetRejectsMalformedSignedCustomMetadata(t *testing.T) {
	const targetName = "windows/x86_64/MyApp.exe"
	custom := json.RawMessage(`{"product":42,"channel":"stable","version":"1.2.3","platform":"windows","architecture":"amd64"}`)
	repo := newTestRepository(t, targetName, []byte("trusted payload"), custom)
	client, _, closeServer := testClient(t, repo)
	defer closeServer()

	_, err := client.FindTarget(TargetQuery{
		Product:      "my-app",
		Channel:      "stable",
		Version:      "1.2.3",
		Platform:     "windows",
		Architecture: "amd64",
	})
	if err == nil {
		t.Fatal("expected malformed signed custom metadata to be rejected")
	}
}

func TestFindTargetRejectsEveryMetadataFieldMismatch(t *testing.T) {
	const targetName = "windows/x86_64/MyApp.exe"
	custom := json.RawMessage(`{"product":"my-app","channel":"stable","version":"1.2.3","platform":"windows","architecture":"amd64"}`)
	repo := newTestRepository(t, targetName, []byte("trusted payload"), custom)

	tests := []struct {
		name  string
		query TargetQuery
	}{
		{
			name: "product",
			query: TargetQuery{
				Product:      "other-app",
				Channel:      "stable",
				Version:      "1.2.3",
				Platform:     "windows",
				Architecture: "amd64",
			},
		},
		{
			name: "channel",
			query: TargetQuery{
				Product:      "my-app",
				Channel:      "beta",
				Version:      "1.2.3",
				Platform:     "windows",
				Architecture: "amd64",
			},
		},
		{
			name: "version",
			query: TargetQuery{
				Product:      "my-app",
				Channel:      "stable",
				Version:      "1.2.4",
				Platform:     "windows",
				Architecture: "amd64",
			},
		},
		{
			name: "platform",
			query: TargetQuery{
				Product:      "my-app",
				Channel:      "stable",
				Version:      "1.2.3",
				Platform:     "linux",
				Architecture: "amd64",
			},
		},
		{
			name: "architecture",
			query: TargetQuery{
				Product:      "my-app",
				Channel:      "stable",
				Version:      "1.2.3",
				Platform:     "windows",
				Architecture: "arm64",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _, closeServer := testClient(t, repo)
			defer closeServer()
			if target, err := client.FindTarget(tt.query); err == nil {
				t.Fatalf("mismatched metadata selected target: %+v", target)
			}
		})
	}
}

func TestFindTargetUsesSignedTUFCustomMetadata(t *testing.T) {
	const targetName = "windows/x86_64/MyApp.exe"
	custom := json.RawMessage(`{"product":"my-app","channel":"stable","version":"1.2.3","platform":"windows","architecture":"amd64"}`)
	repo := newTestRepository(t, targetName, []byte("trusted payload"), custom)
	client, _, closeServer := testClient(t, repo)
	defer closeServer()

	got, err := client.FindTarget(TargetQuery{
		Product:      "my-app",
		Channel:      "stable",
		Version:      "1.2.3",
		Platform:     "windows",
		Architecture: "amd64",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != targetName || got.Version != "1.2.3" {
		t.Fatalf("selected target = %+v", got)
	}
}
