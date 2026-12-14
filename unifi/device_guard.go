package unifi

import (
	"context"
	"net/http"
	"net/url"
)

// DeviceGuardConfig is the writable portion of the per-site Device Guard settings.
// A nil AutoReleaseHours explicitly disables automatic release. Omit LearningEnabled
// on ordinary updates to avoid restarting the controller's learning period.
type DeviceGuardConfig struct {
	Enabled            bool     `json:"enabled"`
	NetworkMode        string   `json:"network_mode"`
	NetworkIDs         []string `json:"network_ids"`
	Response           string   `json:"response"`
	KeepInternetAccess bool     `json:"keep_internet_access"`
	AutoReleaseHours   *int64   `json:"auto_release_hours"`
	ExcludedMACs       []string `json:"excluded_macs"`
	LearningEnabled    *bool    `json:"learning_enabled,omitempty"`
}

// DeviceGuardSetting includes controller-assigned decoys, which are read-only.
type DeviceGuardSetting struct {
	DeviceGuardConfig
	Decoys []DeviceGuardDecoy `json:"decoys"`
}

// DeviceGuardDecoy is a network decoy provisioned by the controller.
type DeviceGuardDecoy struct {
	NetworkID string `json:"network_id"`
	IPAddress string `json:"ip_address"`
	Version   string `json:"version"`
	State     string `json:"state"`
}

func deviceGuardPath(site string) string {
	return "v2/api/site/" + url.PathEscape(site) + "/device-guard/setting"
}

// GetDeviceGuardSetting reads the site's Device Guard configuration and decoys.
func (c *ApiClient) GetDeviceGuardSetting(ctx context.Context, site string) (*DeviceGuardSetting, error) {
	var setting DeviceGuardSetting
	if err := c.do(ctx, http.MethodGet, deviceGuardPath(site), nil, &setting); err != nil {
		return nil, err
	}
	return &setting, nil
}

// UpdateDeviceGuardSetting replaces the writable settings for one site.
func (c *ApiClient) UpdateDeviceGuardSetting(ctx context.Context, site string, config DeviceGuardConfig) error {
	if config.NetworkIDs == nil {
		config.NetworkIDs = []string{}
	}
	if config.ExcludedMACs == nil {
		config.ExcludedMACs = []string{}
	}
	return c.do(ctx, http.MethodPut, deviceGuardPath(site), config, nil)
}
