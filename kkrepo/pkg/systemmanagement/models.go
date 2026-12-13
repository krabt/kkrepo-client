package systemmanagement

import "time"

// ErrorResponse is returned for invalid system-management requests.
type ErrorResponse struct {
	Status  int    `json:"status"`
	Error   string `json:"error"`
	Message string `json:"message"`
	Path    string `json:"path"`
}

// InternalStatus contains the static service startup marker.
type InternalStatus struct {
	Service string `json:"service"`
	Status  string `json:"status"`
}

// UISettingsCommand updates the default UI language and theme.
type UISettingsCommand struct {
	DefaultLanguage *string `json:"defaultLanguage,omitempty"`
	DefaultTheme    *string `json:"defaultTheme,omitempty"`
}

// UISettingsView describes the current UI defaults and supported values.
type UISettingsView struct {
	DefaultLanguage           string    `json:"defaultLanguage"`
	SupportedDefaultLanguages []string  `json:"supportedDefaultLanguages"`
	DefaultTheme              string    `json:"defaultTheme"`
	SupportedDefaultThemes    []string  `json:"supportedDefaultThemes"`
	UpdatedAt                 time.Time `json:"updatedAt"`
}

// OutboundProxySettingsCommand replaces the global outbound proxy settings.
type OutboundProxySettingsCommand struct {
	Revision      int64    `json:"revision"`
	Enabled       bool     `json:"enabled"`
	Type          *string  `json:"type,omitempty"`
	Host          *string  `json:"host,omitempty"`
	Port          *int     `json:"port,omitempty"`
	Username      *string  `json:"username,omitempty"`
	Password      *string  `json:"password,omitempty"`
	ClearPassword bool     `json:"clearPassword,omitempty"`
	BypassHosts   []string `json:"bypassHosts,omitempty"`
}

// OutboundProxySettingsView describes the global proxy without exposing its password.
type OutboundProxySettingsView struct {
	Revision           int64    `json:"revision"`
	Enabled            bool     `json:"enabled"`
	Type               *string  `json:"type"`
	Host               *string  `json:"host"`
	Port               *int     `json:"port"`
	Username           *string  `json:"username"`
	PasswordConfigured bool     `json:"passwordConfigured"`
	BypassHosts        []string `json:"bypassHosts"`
}

// DownloadOffloadSettingsCommand updates reverse-proxy download offloading.
type DownloadOffloadSettingsCommand struct {
	Revision     int64    `json:"revision"`
	Enabled      bool     `json:"enabled"`
	Method       string   `json:"method"`
	CustomHeader string   `json:"customHeader"`
	CustomTarget string   `json:"customTarget"`
	StoreIDs     *[]int64 `json:"storeIds,omitempty"`
}

// DownloadOffloadSettingsView combines saved settings with available choices.
type DownloadOffloadSettingsView struct {
	Revision       int64                   `json:"revision"`
	Enabled        bool                    `json:"enabled"`
	Method         string                  `json:"method"`
	CustomHeader   string                  `json:"customHeader"`
	CustomTarget   string                  `json:"customTarget"`
	StoreIDs       []int64                 `json:"storeIds"`
	TrustedProxies string                  `json:"trustedProxies"`
	Stores         []DownloadOffloadStore  `json:"stores"`
	Methods        []DownloadOffloadMethod `json:"methods"`
}

// DownloadOffloadStore is an available File Blob Store.
type DownloadOffloadStore struct {
	ID           int64    `json:"id"`
	Name         string   `json:"name"`
	Repositories []string `json:"repositories"`
}

// DownloadOffloadMethod describes a reverse-proxy preset.
type DownloadOffloadMethod struct {
	ID             string  `json:"id"`
	Label          string  `json:"label"`
	ResponseHeader *string `json:"responseHeader"`
	Target         *string `json:"target"`
}

// VersionUpdateResponse is the result of a release update check.
type VersionUpdateResponse struct {
	Status          string  `json:"status"`
	CurrentVersion  *string `json:"currentVersion"`
	LatestVersion   *string `json:"latestVersion"`
	UpdateAvailable *bool   `json:"updateAvailable"`
	ReleaseURL      *string `json:"releaseUrl"`
}
