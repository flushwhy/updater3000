package updater

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	tufconfig "github.com/theupdateframework/go-tuf/v2/metadata/config"
	tufupdater "github.com/theupdateframework/go-tuf/v2/metadata/updater"
)

const (
	maxTrustedRootSize   = 512 * 1024
	defaultHTTPTimeout   = 30 * time.Second
	defaultMaxTargetSize = 512 * 1024 * 1024
)

// Config describes a TUF repository and the local state used by its client.
// TrustedRoot must be provisioned by the host application through a trusted
// installation channel. Do not fetch it from MetadataURL on first use.
type Config struct {
	MetadataURL   string
	TargetsURL    string
	TrustedRoot   []byte
	StateDir      string
	HTTPTimeout   time.Duration
	MaxTargetSize int64
}

// Client verifies repository metadata and target files using TUF.
type Client struct {
	mu               sync.Mutex
	installMu        sync.Mutex
	client           *tufupdater.Updater
	refreshAttempted bool
	refreshSucceeded bool
	maxTargetSize    int64
	stateDir         string
}

// New creates a client using a pinned initial TUF root.
func New(config Config) (*Client, error) {
	return newClient(config, nil)
}

func newClient(config Config, transport http.RoundTripper) (*Client, error) {
	if err := validateHTTPSURL(config.MetadataURL); err != nil {
		return nil, fmt.Errorf("metadata URL: %w", err)
	}
	if config.TargetsURL != "" {
		if err := validateHTTPSURL(config.TargetsURL); err != nil {
			return nil, fmt.Errorf("targets URL: %w", err)
		}
	}
	if len(config.TrustedRoot) == 0 || len(config.TrustedRoot) > maxTrustedRootSize {
		return nil, fmt.Errorf("trusted root must be between 1 byte and %d bytes", maxTrustedRootSize)
	}
	if strings.TrimSpace(config.StateDir) == "" {
		return nil, errors.New("state directory is required")
	}

	stateDir, err := filepath.Abs(config.StateDir)
	if err != nil {
		return nil, fmt.Errorf("resolve state directory: %w", err)
	}
	metadataDir := filepath.Join(stateDir, "metadata")
	targetsDir := filepath.Join(stateDir, "targets")
	for _, dir := range []string{stateDir, metadataDir, targetsDir} {
		if err := ensurePrivateDir(dir); err != nil {
			return nil, fmt.Errorf("prepare updater state directory: %w", err)
		}
	}

	cfg, err := tufconfig.New(config.MetadataURL, config.TrustedRoot)
	if err != nil {
		return nil, fmt.Errorf("configure TUF client: %w", err)
	}
	cfg.LocalMetadataDir = metadataDir
	cfg.LocalTargetsDir = targetsDir
	if config.TargetsURL != "" {
		cfg.RemoteTargetsURL = config.TargetsURL
	}
	cfg.PrefixTargetsWithHash = true

	maxTargetSize := config.MaxTargetSize
	if maxTargetSize <= 0 {
		maxTargetSize = defaultMaxTargetSize
	}

	timeout := config.HTTPTimeout
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	if transport == nil {
		base := http.DefaultTransport.(*http.Transport).Clone()
		base.DialContext = (&net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}).DialContext
		base.TLSHandshakeTimeout = timeout
		base.ResponseHeaderTimeout = timeout
		transport = base
	}
	httpClient := &http.Client{
		Transport: &timeoutRoundTripper{
			base:          transport,
			headerTimeout: timeout,
			bodyTimeout:   timeout,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" {
				return errors.New("redirects must use HTTPS")
			}
			return nil
		},
	}
	if err := cfg.SetDefaultFetcherHTTPClient(httpClient); err != nil {
		return nil, fmt.Errorf("configure TUF fetcher: %w", err)
	}

	tufClient, err := tufupdater.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize TUF client: %w", err)
	}
	return &Client{client: tufClient, maxTargetSize: maxTargetSize, stateDir: stateDir}, nil
}

// Refresh updates trusted TUF metadata. The go-tuf client permits one refresh
// per instance; create a new Client for a later update check.
func (c *Client) Refresh() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.refreshLocked()
}

func (c *Client) refreshLocked() error {
	if c.refreshAttempted {
		if c.refreshSucceeded {
			return nil
		}
		return errors.New("metadata refresh failed; create a new client before retrying")
	}
	c.refreshAttempted = true
	if err := c.client.Refresh(); err != nil {
		return fmt.Errorf("refresh TUF metadata: %w", err)
	}
	c.refreshSucceeded = true
	return nil
}

// DownloadTarget retrieves a named TUF target and verifies its length and
// hashes against authenticated metadata before returning its bytes. The
// verified target is cached under StateDir/targets; it is not installed.
func (c *Client) DownloadTarget(name string) ([]byte, error) {
	if err := validateTargetName(name); err != nil {
		return nil, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.refreshLocked(); err != nil {
		return nil, err
	}
	info, err := c.client.GetTargetInfo(name)
	if err != nil {
		return nil, fmt.Errorf("find target %q: %w", name, err)
	}
	if info.Length <= 0 || info.Length > c.maxTargetSize {
		return nil, fmt.Errorf("target %q has invalid or excessive size: %d bytes (limit %d)", name, info.Length, c.maxTargetSize)
	}
	_, data, err := c.client.DownloadTarget(info, "", "")
	if err != nil {
		return nil, fmt.Errorf("download target %q: %w", name, err)
	}
	return data, nil
}

func validateHTTPSURL(raw string) error {
	if strings.Contains(raw, "#") {
		return errors.New("query strings and fragments are not supported")
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return errors.New("an HTTPS URL with a host and no user information is required")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return errors.New("query strings and fragments are not supported")
	}
	return nil
}

func validateTargetName(name string) error {
	if name == "" || strings.Contains(name, "\\") || path.IsAbs(name) || path.Clean(name) != name {
		return errors.New("target name must be a clean relative slash-separated path")
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return errors.New("target name contains an unsafe path component")
		}
	}
	return nil
}

func ensurePrivateDir(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return err
	}
	return enforcePrivateDirACL(dir)
}
