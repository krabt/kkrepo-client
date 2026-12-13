// Package systemmanagement provides a sub-client for system-level settings and updates.
package systemmanagement

import (
	"context"
	"net/http"
	"net/url"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

// Client executes system-management API operations using the shared kkRepo client.
type Client struct {
	client *client.Client
}

// NewClient creates a system-management sub-client.
func NewClient(c *client.Client) *Client {
	return &Client{client: c}
}

// GetInternalStatus reads the service status marker.
func (c *Client) GetInternalStatus(ctx context.Context) (*InternalStatus, error) {
	var result InternalStatus
	if err := c.client.Do(ctx, http.MethodGet, "internal/status", nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetUISettings reads the public UI defaults and supported values.
func (c *Client) GetUISettings(ctx context.Context) (*UISettingsView, error) {
	var result UISettingsView
	if err := c.client.Do(ctx, http.MethodGet, "internal/ui-settings", nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateUISettings updates the default UI language and theme.
func (c *Client) UpdateUISettings(ctx context.Context, request UISettingsCommand) (*UISettingsView, error) {
	var result UISettingsView
	if err := c.client.Do(ctx, http.MethodPut, "internal/ui-settings", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetOutboundProxySettings reads global outbound proxy settings.
func (c *Client) GetOutboundProxySettings(ctx context.Context) (*OutboundProxySettingsView, error) {
	var result OutboundProxySettingsView
	if err := c.client.Do(ctx, http.MethodGet, "internal/proxy-settings", nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateOutboundProxySettings replaces global outbound proxy settings.
func (c *Client) UpdateOutboundProxySettings(ctx context.Context, request OutboundProxySettingsCommand) (*OutboundProxySettingsView, error) {
	var result OutboundProxySettingsView
	if err := c.client.Do(ctx, http.MethodPut, "internal/proxy-settings", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetDownloadOffloadSettings reads saved download-offload settings and choices.
func (c *Client) GetDownloadOffloadSettings(ctx context.Context) (*DownloadOffloadSettingsView, error) {
	var result DownloadOffloadSettingsView
	if err := c.client.Do(ctx, http.MethodGet, "internal/download-offload", nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateDownloadOffloadSettings saves download-offload settings.
func (c *Client) UpdateDownloadOffloadSettings(ctx context.Context, request DownloadOffloadSettingsCommand) (*DownloadOffloadSettingsView, error) {
	var result DownloadOffloadSettingsView
	if err := c.client.Do(ctx, http.MethodPut, "internal/download-offload", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// CheckForVersionUpdate checks the current version against the public release source.
func (c *Client) CheckForVersionUpdate(ctx context.Context, currentVersion string) (*VersionUpdateResponse, error) {
	query := url.Values{"currentVersion": {currentVersion}}
	var result VersionUpdateResponse
	if err := c.client.Do(ctx, http.MethodGet, "internal/version-update?"+query.Encode(), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}
