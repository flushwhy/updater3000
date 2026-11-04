package updater

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/theupdateframework/go-tuf/v2/metadata"
)

type TargetQuery struct {
	Product      string
	Channel      string
	Version      string
	Platform     string
	Architecture string
}

type Target struct {
	Name    string
	Version string
}

type targetCustom struct {
	Product      string `json:"product"`
	Channel      string `json:"channel"`
	Version      string `json:"version"`
	Platform     string `json:"platform"`
	Architecture string `json:"architecture"`
}

// FindTarget returns the single top-level TUF target matching every query
// field. The fields are read from TUF-authenticated target custom metadata;
// callers cannot select an arbitrary URL or bypass target verification.
func (c *Client) FindTarget(query TargetQuery) (Target, error) {
	if err := validateTargetQuery(query); err != nil {
		return Target{}, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.refreshLocked(); err != nil {
		return Target{}, err
	}
	return selectTarget(c.client.GetTopLevelTargets(), query)
}

func selectTarget(targets map[string]*metadata.TargetFiles, query TargetQuery) (Target, error) {
	var match Target
	for name, info := range targets {
		if info == nil || info.Custom == nil {
			continue
		}

		var custom targetCustom
		if err := json.Unmarshal(*info.Custom, &custom); err != nil {
			return Target{}, fmt.Errorf("invalid custom metadata for target %q: %w", name, err)
		}
		if custom.Product != query.Product ||
			custom.Channel != query.Channel ||
			custom.Version != query.Version ||
			custom.Platform != query.Platform ||
			custom.Architecture != query.Architecture {
			continue
		}
		if match.Name != "" {
			return Target{}, fmt.Errorf("multiple TUF targets match product %q, channel %q, version %q, platform %q, architecture %q",
				query.Product, query.Channel, query.Version, query.Platform, query.Architecture)
		}
		match = Target{Name: name, Version: custom.Version}
	}

	if match.Name == "" {
		return Target{}, errors.New("no TUF target matches the requested product, channel, version, platform, and architecture")
	}
	return match, nil
}

func validateTargetQuery(query TargetQuery) error {
	fields := []struct {
		name  string
		value string
	}{
		{"product", query.Product},
		{"channel", query.Channel},
		{"version", query.Version},
		{"platform", query.Platform},
		{"architecture", query.Architecture},
	}
	for _, field := range fields {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("target query %s is required", field.name)
		}
	}
	return nil
}
