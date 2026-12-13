package repositories

import "time"

// ManagementError is the JSON error shape used by repository-management endpoints.
type ManagementError struct {
	Message string `json:"message"`
}

// RepositoryFormat identifies a repository's package format.
type RepositoryFormat string

const (
	RepositoryFormatMaven2        RepositoryFormat = "maven2"
	RepositoryFormatNPM           RepositoryFormat = "npm"
	RepositoryFormatOHPM          RepositoryFormat = "ohpm"
	RepositoryFormatPyPI          RepositoryFormat = "pypi"
	RepositoryFormatCargo         RepositoryFormat = "cargo"
	RepositoryFormatPub           RepositoryFormat = "pub"
	RepositoryFormatComposer      RepositoryFormat = "composer"
	RepositoryFormatGo            RepositoryFormat = "go"
	RepositoryFormatHelm          RepositoryFormat = "helm"
	RepositoryFormatDocker        RepositoryFormat = "docker"
	RepositoryFormatNuGet         RepositoryFormat = "nuget"
	RepositoryFormatRubyGems      RepositoryFormat = "rubygems"
	RepositoryFormatYum           RepositoryFormat = "yum"
	RepositoryFormatTerraform     RepositoryFormat = "terraform"
	RepositoryFormatSwift         RepositoryFormat = "swift"
	RepositoryFormatAnsibleGalaxy RepositoryFormat = "ansiblegalaxy"
	RepositoryFormatConda         RepositoryFormat = "conda"
	RepositoryFormatConan         RepositoryFormat = "conan"
	RepositoryFormatApt           RepositoryFormat = "apt"
	RepositoryFormatAlpine        RepositoryFormat = "alpine"
	RepositoryFormatR             RepositoryFormat = "r"
	RepositoryFormatHuggingFace   RepositoryFormat = "huggingface"
	RepositoryFormatGitLFS        RepositoryFormat = "gitlfs"
	RepositoryFormatRaw           RepositoryFormat = "raw"
)

// RepositoryType identifies how a repository handles components.
type RepositoryType string

const (
	RepositoryTypeHosted RepositoryType = "HOSTED"
	RepositoryTypeProxy  RepositoryType = "PROXY"
	RepositoryTypeGroup  RepositoryType = "GROUP"
)

// RepositoryRecipe describes a supported repository recipe.
type RepositoryRecipe struct {
	Name   string           `json:"name"`
	Format RepositoryFormat `json:"format"`
	Type   RepositoryType   `json:"type"`
}

// CreateRepositoryRequest configures a repository to create.
type CreateRepositoryRequest struct {
	Name                        string                `json:"name"`
	Recipe                      string                `json:"recipe"`
	Online                      *bool                 `json:"online,omitempty"`
	BlobStoreName               string                `json:"blobStoreName"`
	StrictContentTypeValidation *bool                 `json:"strictContentTypeValidation,omitempty"`
	Hosted                      *HostedSettings       `json:"hosted,omitempty"`
	Proxy                       *ProxySettingsRequest `json:"proxy,omitempty"`
	Raw                         *RawSettings          `json:"raw,omitempty"`
	Docker                      *DockerSettings       `json:"docker,omitempty"`
	Cargo                       *CargoSettings        `json:"cargo,omitempty"`
	Group                       *GroupSettings        `json:"group,omitempty"`
	Apt                         *AptSettings          `json:"apt,omitempty"`
	Alpine                      *AlpineSettings       `json:"alpine,omitempty"`
	Pypi                        *PypiSettings         `json:"pypi,omitempty"`
	Yum                         *YumSettings          `json:"yum,omitempty"`
	Conan                       *ConanSettings        `json:"conan,omitempty"`
	RoutingRuleName             *string               `json:"routingRuleName,omitempty"`
}

// UpdateRepositoryRequest contains partial repository configuration updates.
type UpdateRepositoryRequest struct {
	Online                      *bool                 `json:"online,omitempty"`
	BlobStoreName               *string               `json:"blobStoreName,omitempty"`
	StrictContentTypeValidation *bool                 `json:"strictContentTypeValidation,omitempty"`
	Hosted                      *HostedSettings       `json:"hosted,omitempty"`
	Proxy                       *ProxySettingsRequest `json:"proxy,omitempty"`
	Raw                         *RawSettings          `json:"raw,omitempty"`
	Docker                      *DockerSettings       `json:"docker,omitempty"`
	Cargo                       *CargoSettings        `json:"cargo,omitempty"`
	Group                       *GroupSettings        `json:"group,omitempty"`
	Apt                         *AptSettings          `json:"apt,omitempty"`
	Alpine                      *AlpineSettings       `json:"alpine,omitempty"`
	Pypi                        *PypiSettings         `json:"pypi,omitempty"`
	Yum                         *YumSettings          `json:"yum,omitempty"`
	Conan                       *ConanSettings        `json:"conan,omitempty"`
	RoutingRuleName             *string               `json:"routingRuleName,omitempty"`
}

// RepositoryView describes a repository and its configuration.
type RepositoryView struct {
	ID                          int64              `json:"id"`
	Name                        string             `json:"name"`
	Recipe                      string             `json:"recipe"`
	Format                      RepositoryFormat   `json:"format"`
	Type                        RepositoryType     `json:"type"`
	Online                      bool               `json:"online"`
	BlobStoreName               *string            `json:"blobStoreName"`
	StrictContentTypeValidation bool               `json:"strictContentTypeValidation"`
	URL                         string             `json:"url"`
	Hosted                      *HostedSettings    `json:"hosted"`
	Proxy                       *ProxySettingsView `json:"proxy"`
	Raw                         *RawSettings       `json:"raw"`
	Docker                      *DockerSettings    `json:"docker"`
	Cargo                       *CargoSettings     `json:"cargo"`
	Group                       *GroupSettings     `json:"group"`
	Apt                         *AptSettings       `json:"apt"`
	Alpine                      *AlpineSettings    `json:"alpine"`
	Pypi                        *PypiSettings      `json:"pypi"`
	Yum                         *YumSettings       `json:"yum"`
	Conan                       *ConanSettings     `json:"conan"`
	RoutingRuleName             *string            `json:"routingRuleName"`
}

// HostedSettings configures a hosted repository.
type HostedSettings struct {
	WritePolicy   *string `json:"writePolicy,omitempty"`
	VersionPolicy *string `json:"versionPolicy,omitempty"`
	LayoutPolicy  *string `json:"layoutPolicy,omitempty"`
}

// ProxySettingsRequest configures a proxy repository.
type ProxySettingsRequest struct {
	RemoteURL                       *string            `json:"remoteUrl,omitempty"`
	ContentMaxAgeMinutes            *int               `json:"contentMaxAgeMinutes,omitempty"`
	MetadataMaxAgeMinutes           *int               `json:"metadataMaxAgeMinutes,omitempty"`
	AutoBlock                       *bool              `json:"autoBlock,omitempty"`
	RemoteUsername                  *string            `json:"remoteUsername,omitempty"`
	RemotePassword                  *string            `json:"remotePassword,omitempty"`
	RemotePasswordConfigured        *bool              `json:"remotePasswordConfigured,omitempty"`
	RemoteBearerToken               *string            `json:"remoteBearerToken,omitempty"`
	RemoteBearerTokenConfigured     *bool              `json:"remoteBearerTokenConfigured,omitempty"`
	OutboundProxyType               *string            `json:"outboundProxyType,omitempty"`
	OutboundProxyHost               *string            `json:"outboundProxyHost,omitempty"`
	OutboundProxyPort               *int               `json:"outboundProxyPort,omitempty"`
	OutboundProxyUsername           *string            `json:"outboundProxyUsername,omitempty"`
	OutboundProxyPassword           *string            `json:"outboundProxyPassword,omitempty"`
	OutboundProxyPasswordConfigured *bool              `json:"outboundProxyPasswordConfigured,omitempty"`
	MinimumReleaseAgeMinutes        *int               `json:"minimumReleaseAgeMinutes,omitempty"`
	AllowedRedirectHosts            []string           `json:"allowedRedirectHosts,omitempty"`
	RemoteAuthenticationType        *string            `json:"remoteAuthenticationType,omitempty"`
	RemoteNTLMDomain                *string            `json:"remoteNtlmDomain,omitempty"`
	RemoteNTLMHost                  *string            `json:"remoteNtlmHost,omitempty"`
	StreamingEnabled                *bool              `json:"streamingEnabled,omitempty"`
	OutboundProxyMode               *OutboundProxyMode `json:"outboundProxyMode,omitempty"`
	BlockOutboundConnections        *bool              `json:"blockOutboundConnections,omitempty"`
}

// ProxySettingsView describes proxy settings without exposing stored secrets.
type ProxySettingsView struct {
	RemoteURL                       *string            `json:"remoteUrl"`
	ContentMaxAgeMinutes            *int               `json:"contentMaxAgeMinutes"`
	MetadataMaxAgeMinutes           *int               `json:"metadataMaxAgeMinutes"`
	AutoBlock                       *bool              `json:"autoBlock"`
	RemoteUsername                  *string            `json:"remoteUsername"`
	RemotePassword                  *string            `json:"remotePassword"`
	RemotePasswordConfigured        *bool              `json:"remotePasswordConfigured"`
	RemoteBearerToken               *string            `json:"remoteBearerToken"`
	RemoteBearerTokenConfigured     *bool              `json:"remoteBearerTokenConfigured"`
	OutboundProxyType               *string            `json:"outboundProxyType"`
	OutboundProxyHost               *string            `json:"outboundProxyHost"`
	OutboundProxyPort               *int               `json:"outboundProxyPort"`
	OutboundProxyUsername           *string            `json:"outboundProxyUsername"`
	OutboundProxyPassword           *string            `json:"outboundProxyPassword"`
	OutboundProxyPasswordConfigured *bool              `json:"outboundProxyPasswordConfigured"`
	MinimumReleaseAgeMinutes        *int               `json:"minimumReleaseAgeMinutes"`
	AllowedRedirectHosts            []string           `json:"allowedRedirectHosts"`
	RemoteAuthenticationType        *string            `json:"remoteAuthenticationType"`
	RemoteNTLMDomain                *string            `json:"remoteNtlmDomain"`
	RemoteNTLMHost                  *string            `json:"remoteNtlmHost"`
	StreamingEnabled                *bool              `json:"streamingEnabled"`
	OutboundProxyMode               *OutboundProxyMode `json:"outboundProxyMode"`
	BlockOutboundConnections        *bool              `json:"blockOutboundConnections"`
}

// RawSettings configures a raw repository.
type RawSettings struct {
	ContentDisposition *string `json:"contentDisposition,omitempty"`
}

// DockerSettings configures Docker repository connectors.
type DockerSettings struct {
	ConnectorEnabled      *bool   `json:"connectorEnabled,omitempty"`
	ConnectorPort         *int    `json:"connectorPort,omitempty"`
	ConnectorPublicURL    *string `json:"connectorPublicUrl,omitempty"`
	HTTPSConnectorEnabled *bool   `json:"httpsConnectorEnabled,omitempty"`
	HTTPSConnectorPort    *int    `json:"httpsConnectorPort,omitempty"`
	TLSBundle             *string `json:"tlsBundle,omitempty"`
}

// CargoSettings configures Cargo repository authentication.
type CargoSettings struct {
	RequireAuthentication *bool `json:"requireAuthentication,omitempty"`
}

// GroupSettings configures a group repository.
type GroupSettings struct {
	MemberNames []string `json:"memberNames,omitempty"`
}

// AptSettings configures an APT repository.
type AptSettings struct {
	Distribution        *string  `json:"distribution,omitempty"`
	Component           *string  `json:"component,omitempty"`
	Architectures       []string `json:"architectures,omitempty"`
	Flat                *bool    `json:"flat,omitempty"`
	EnforceDistribution *bool    `json:"enforceDistribution,omitempty"`
	MetadataMode        *string  `json:"metadataMode,omitempty"`
	ValidUntilDays      *int     `json:"validUntilDays,omitempty"`
	Origin              *string  `json:"origin,omitempty"`
	Label               *string  `json:"label,omitempty"`
}

// AlpineSettings configures an Alpine repository.
type AlpineSettings struct {
	Distributions            []string `json:"distributions,omitempty"`
	Channels                 []string `json:"channels,omitempty"`
	Architectures            []string `json:"architectures,omitempty"`
	MetadataMode             *string  `json:"metadataMode,omitempty"`
	VerifyUpstreamSignatures *bool    `json:"verifyUpstreamSignatures,omitempty"`
	StaleIfError             *bool    `json:"staleIfError,omitempty"`
	KeyFilename              *string  `json:"keyFilename,omitempty"`
	SignatureType            *string  `json:"signatureType,omitempty"`
	Description              *string  `json:"description,omitempty"`
	UpstreamPublicKeys       []string `json:"upstreamPublicKeys,omitempty"`
}

// PypiSettings configures a PyPI repository.
type PypiSettings struct {
	IndexPath *string `json:"indexPath,omitempty"`
}

// YumSettings configures a Yum repository.
type YumSettings struct {
	RepodataDepth *int `json:"repodataDepth,omitempty"`
}

// ConanSettings configures or describes Conan manifest limits.
type ConanSettings struct {
	ManifestMaxEntries *int `json:"manifestMaxEntries,omitempty"`
	ManifestMaxBytes   *int `json:"manifestMaxBytes,omitempty"`
}

// OutboundProxyMode describes the outbound proxy mode for a repository.
type OutboundProxyMode string

const (
	OutboundProxyModeDirect   OutboundProxyMode = "DIRECT"
	OutboundProxyModeInherit  OutboundProxyMode = "INHERIT"
	OutboundProxyModeOverride OutboundProxyMode = "OVERRIDE"
)

// MembersRequest replaces the members of a group repository.
type MembersRequest struct {
	MemberNames *[]string `json:"memberNames,omitempty"`
}

// RepositoryOutboundProxyCommand configures a repository's outbound proxy.
type RepositoryOutboundProxyCommand struct {
	Mode          OutboundProxyMode  `json:"mode"`
	Type          *string            `json:"type,omitempty"`
	Host          *string            `json:"host,omitempty"`
	Port          *int               `json:"port,omitempty"`
	Username      *string            `json:"username,omitempty"`
	Password      *string            `json:"password,omitempty"`
	ClearPassword *bool              `json:"clearPassword,omitempty"`
	ExpectedMode  *OutboundProxyMode `json:"expectedMode,omitempty"`
}

// OutboundProxyTestCommand contains candidate system proxy settings for a probe.
type OutboundProxyTestCommand struct {
	Revision      *int64   `json:"revision"`
	Enabled       bool     `json:"enabled,omitempty"`
	Type          *string  `json:"type,omitempty"`
	Host          *string  `json:"host,omitempty"`
	Port          *int     `json:"port,omitempty"`
	Username      *string  `json:"username,omitempty"`
	Password      *string  `json:"password,omitempty"`
	ClearPassword *bool    `json:"clearPassword,omitempty"`
	BypassHosts   []string `json:"bypassHosts,omitempty"`
}

// OutboundProxyProbeResult contains an outbound connectivity probe outcome.
type OutboundProxyProbeResult struct {
	Outcome string `json:"outcome"`
	Status  *int   `json:"status"`
	Proxied bool   `json:"proxied"`
}

// AptRebuildRequest optionally limits a metadata rebuild to one distribution.
type AptRebuildRequest struct {
	Distribution *string `json:"distribution,omitempty"`
}

// AptSigningKeyRequest imports or generates an APT signing key.
type AptSigningKeyRequest struct {
	PrivateKey *string `json:"privateKey,omitempty"`
	Passphrase *string `json:"passphrase,omitempty"`
	Generate   *bool   `json:"generate,omitempty"`
}

// AptRepositoryStatus describes APT publication state.
type AptRepositoryStatus struct {
	Suites             []AptSuiteStatus `json:"suites"`
	ActiveKey          *AptKeyStatus    `json:"activeKey"`
	ProxyDistributions []AptProxyStatus `json:"proxyDistributions"`
}

// AptSuiteStatus describes publication status for an APT suite.
type AptSuiteStatus struct {
	Distribution       string     `json:"distribution"`
	DesiredRevision    int64      `json:"desiredRevision"`
	PublishedRevision  int64      `json:"publishedRevision"`
	SigningKeyRevision int        `json:"signingKeyRevision"`
	LastPublishedAt    *time.Time `json:"lastPublishedAt"`
	LastError          *string    `json:"lastError"`
	LastErrorAt        *time.Time `json:"lastErrorAt"`
}

// AptKeyStatus describes the active APT signing key without private material.
type AptKeyStatus struct {
	Revision    int       `json:"revision"`
	KeyID       string    `json:"keyId"`
	Fingerprint string    `json:"fingerprint"`
	CreatedAt   time.Time `json:"createdAt"`
}

// AptProxyStatus describes the observed state of an APT proxy distribution.
type AptProxyStatus struct {
	Distribution      string    `json:"distribution"`
	ReleaseIdentity   string    `json:"releaseIdentity"`
	IndexCount        int       `json:"indexCount"`
	SignatureVerified bool      `json:"signatureVerified"`
	ObservedAt        time.Time `json:"observedAt"`
}

// ConanRepositoryStatus contains Conan registry counters.
type ConanRepositoryStatus struct {
	RepositoryRevision int64 `json:"repositoryRevision"`
	Recipes            int64 `json:"recipes"`
	RecipeRevisions    int64 `json:"recipeRevisions"`
	Packages           int64 `json:"packages"`
	PackageRevisions   int64 `json:"packageRevisions"`
	CommittedFiles     int64 `json:"committedFiles"`
	OpenUploadSessions int64 `json:"openUploadSessions"`
	CachedProxyFiles   int64 `json:"cachedProxyFiles"`
}

// AlpineRebuildRequest selects a namespace to rebuild.
type AlpineRebuildRequest struct {
	Namespace string `json:"namespace"`
}

// AlpineSigningKeyRequest imports or generates an Alpine signing key.
type AlpineSigningKeyRequest struct {
	PrivateKey    *string `json:"privateKey,omitempty"`
	KeyFilename   *string `json:"keyFilename,omitempty"`
	SignatureType *string `json:"signatureType,omitempty"`
	Generate      *bool   `json:"generate,omitempty"`
}

// AlpineRepositoryStatus describes Alpine publication state.
type AlpineRepositoryStatus struct {
	Namespaces      []AlpineNamespaceStatus `json:"namespaces"`
	ActiveKey       *AlpineKeyStatus        `json:"activeKey"`
	ProxyNamespaces []AlpineProxyStatus     `json:"proxyNamespaces"`
}

// AlpineNamespaceStatus describes publication status for an Alpine namespace.
type AlpineNamespaceStatus struct {
	Namespace          string     `json:"namespace"`
	DesiredRevision    int64      `json:"desiredRevision"`
	PublishedRevision  int64      `json:"publishedRevision"`
	SigningKeyRevision int        `json:"signingKeyRevision"`
	LastPublishedAt    *time.Time `json:"lastPublishedAt"`
	LastError          *string    `json:"lastError"`
	LastErrorAt        *time.Time `json:"lastErrorAt"`
}

// AlpineKeyStatus describes the active Alpine signing key without private material.
type AlpineKeyStatus struct {
	Revision      int       `json:"revision"`
	Filename      string    `json:"filename"`
	Fingerprint   string    `json:"fingerprint"`
	SignatureType string    `json:"signatureType"`
	CreatedAt     time.Time `json:"createdAt"`
}

// AlpinePublicKeyResponse contains the downloaded key bytes and response media type.
type AlpinePublicKeyResponse struct {
	Body        []byte
	ContentType string
}

// AlpineProxyStatus describes an Alpine proxy namespace's observed state.
type AlpineProxyStatus struct {
	Namespace         string    `json:"namespace"`
	IndexIdentity     string    `json:"indexIdentity"`
	SignatureVerified bool      `json:"signatureVerified"`
	ObservedAt        time.Time `json:"observedAt"`
}

// RRepositoryStatus describes R repository index state.
type RRepositoryStatus struct {
	Namespaces      []RNamespaceStatus `json:"namespaces"`
	ProxyNamespaces []RProxyStatus     `json:"proxyNamespaces"`
}

// RNamespaceStatus describes publication status for an R namespace.
type RNamespaceStatus struct {
	Namespace         string     `json:"namespace"`
	DesiredRevision   int64      `json:"desiredRevision"`
	PublishedRevision int64      `json:"publishedRevision"`
	CodecRevision     int        `json:"codecRevision"`
	LastPublishedAt   *time.Time `json:"lastPublishedAt"`
	LastError         *string    `json:"lastError"`
	LastErrorAt       *time.Time `json:"lastErrorAt"`
}

// RProxyStatus describes the projected state of an R proxy namespace.
type RProxyStatus struct {
	Namespace          string    `json:"namespace"`
	IndexIdentity      string    `json:"indexIdentity"`
	ProjectionVerified bool      `json:"projectionVerified"`
	ObservedAt         time.Time `json:"observedAt"`
}

// RepositoryUsageSnapshot is a cached usage snapshot keyed by repository ID.
type RepositoryUsageSnapshot struct {
	Usage         map[string]RepositoryUsage `json:"usage"`
	CalculatedAt  time.Time                  `json:"calculatedAt"`
	MaxAgeSeconds int64                      `json:"maxAgeSeconds"`
}

// RepositoryUsage contains decimal-string counters for a repository.
type RepositoryUsage struct {
	AssetCount       string `json:"assetCount"`
	TotalBytes       string `json:"totalBytes"`
	UnknownSizeCount string `json:"unknownSizeCount"`
}
