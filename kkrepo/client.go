// Package kkrepo provides the top-level client for the kkRepo management API.
package kkrepo

import (
	"net/http"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/blobstores"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/cleanup"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/dockerregistry"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/migration"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/repositories"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/routingrules"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/security"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/securityscanning"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/systemmanagement"
	"resty.dev/v3"
)

// Option configures the underlying HTTP client.
type Option = client.Option

// Client aggregates the available kkRepo API services.
type Client struct {
	client *client.Client

	BlobStores       *blobstores.Client
	Cleanup          *cleanup.Client
	DockerRegistry   *dockerregistry.Client
	NexusMigration   *migration.Client
	Repositories     *repositories.Client
	RoutingRules     *routingrules.Client
	Security         *security.Client
	SecurityScanning *securityscanning.Client
	SystemManagement *systemmanagement.Client
}

// NewClient creates a client for baseURL and initializes all API services.
func NewClient(baseURL string, options ...Option) *Client {
	apiClient := client.NewClient(baseURL, options...)
	return &Client{
		client:           apiClient,
		BlobStores:       blobstores.NewClient(apiClient),
		Cleanup:          cleanup.NewClient(apiClient),
		DockerRegistry:   dockerregistry.NewClient(apiClient),
		NexusMigration:   migration.NewClient(apiClient),
		Repositories:     repositories.NewClient(apiClient),
		RoutingRules:     routingrules.NewClient(apiClient),
		Security:         security.NewClient(apiClient),
		SecurityScanning: securityscanning.NewClient(apiClient),
		SystemManagement: systemmanagement.NewClient(apiClient),
	}
}

// WithBasicAuth configures HTTP Basic authentication.
func WithBasicAuth(username, password string) Option {
	return client.WithBasicAuth(username, password)
}

// WithInsecureSkipVerify disables TLS certificate verification.
// Use only in trusted development environments; it is vulnerable to
// man-in-the-middle attacks.
func WithInsecureSkipVerify() Option {
	return client.WithInsecureSkipVerify()
}

// WithHTTPClient replaces the underlying net/http client.
func WithHTTPClient(httpClient *http.Client) Option {
	return client.WithHTTPClient(httpClient)
}

// WithRestyOption applies a custom configuration to the underlying Resty client.
func WithRestyOption(configure func(*resty.Client)) Option {
	return client.WithRestyOption(configure)
}

type (
	APIError               = client.APIError
	BlobStoreProbeResult   = blobstores.BlobStoreProbeResult
	BlobStoreRequestFields = blobstores.BlobStoreRequestFields
	BlobStoreSummary       = blobstores.BlobStoreSummary
	BlobStoreUsage         = blobstores.BlobStoreUsage
	BlobStoreUsageSnapshot = blobstores.BlobStoreUsageSnapshot
	BlobStoreView          = blobstores.BlobStoreView
	BlobStoresResponse     = blobstores.BlobStoresResponse
	CreateBlobStoreRequest = blobstores.CreateBlobStoreRequest
	ManagementError        = blobstores.ManagementError
	UpdateBlobStoreRequest = blobstores.UpdateBlobStoreRequest

	CleanupError                   = cleanup.CleanupError
	CleanupCriteria                = cleanup.CleanupCriteria
	CleanupFormatCapability        = cleanup.CleanupFormatCapability
	MavenSnapshotCleanupCriteria   = cleanup.MavenSnapshotCleanupCriteria
	MavenSnapshotCriteria          = cleanup.MavenSnapshotCriteria
	CleanupPolicy                  = cleanup.CleanupPolicy
	CleanupPolicyPage              = cleanup.CleanupPolicyPage
	CleanupPolicyRequest           = cleanup.CleanupPolicyRequest
	CleanupPolicyRevisionConflict  = cleanup.CleanupPolicyRevisionConflict
	CleanupPolicyView              = cleanup.CleanupPolicyView
	CleanupProtectionCommand       = cleanup.CleanupProtectionCommand
	CleanupProtectionConflict      = cleanup.CleanupProtectionConflict
	CleanupProtectionView          = cleanup.CleanupProtectionView
	CleanupRun                     = cleanup.CleanupRun
	CleanupRunCommand              = cleanup.CleanupRunCommand
	CleanupRunDetailView           = cleanup.CleanupRunDetailView
	CleanupRunItem                 = cleanup.CleanupRunItem
	CleanupRunPage                 = cleanup.CleanupRunPage
	CleanupRunRepository           = cleanup.CleanupRunRepository
	CleanupRunView                 = cleanup.CleanupRunView
	CleanupSchedule                = cleanup.CleanupSchedule
	CleanupScheduleCommand         = cleanup.CleanupScheduleCommand
	CleanupSchedulePreview         = cleanup.CleanupSchedulePreview
	CleanupTargetRepository        = cleanup.CleanupTargetRepository
	StandardCleanupCriteria        = cleanup.StandardCleanupCriteria
	ScopedCleanupCriteria          = cleanup.ScopedCleanupCriteria
	CreateCleanupPolicyRequest     = cleanup.CreateCleanupPolicyRequest
	CreateCleanupProtectionRequest = cleanup.CreateCleanupProtectionRequest
	UpdateCleanupPolicyRequest     = cleanup.UpdateCleanupPolicyRequest
	UpdateCleanupProtectionRequest = cleanup.UpdateCleanupProtectionRequest
	ListCleanupPoliciesParams      = cleanup.ListPoliciesParams
	ListCleanupRunsParams          = cleanup.ListRunsParams
	ListCleanupRunItemsParams      = cleanup.ListRunItemsParams
	ListCleanupProtectionsParams   = cleanup.ListProtectionsParams
	NexusMigrationCommand          = migration.NexusMigrationCommand
	NexusMigrationPreflight        = migration.NexusMigrationPreflight
	NexusMigrationResult           = migration.NexusMigrationResult
	RepositoryDataMigrationCommand = migration.RepositoryDataMigrationCommand
	RepositoryDataMigrationStatus  = migration.RepositoryDataMigrationStatus
	RoutingRuleConfiguration       = routingrules.RoutingRuleConfiguration
	RoutingRuleMode                = routingrules.RoutingRuleMode
	RoutingRulePreview             = routingrules.RoutingRulePreview
	RoutingRulePreviewResult       = routingrules.RoutingRulePreviewResult

	DownloadOffloadMethod          = systemmanagement.DownloadOffloadMethod
	DownloadOffloadSettingsCommand = systemmanagement.DownloadOffloadSettingsCommand
	DownloadOffloadSettingsView    = systemmanagement.DownloadOffloadSettingsView
	DownloadOffloadStore           = systemmanagement.DownloadOffloadStore
	ErrorResponse                  = systemmanagement.ErrorResponse
	InternalStatus                 = systemmanagement.InternalStatus
	OutboundProxySettingsCommand   = systemmanagement.OutboundProxySettingsCommand
	OutboundProxySettingsView      = systemmanagement.OutboundProxySettingsView
	UISettingsCommand              = systemmanagement.UISettingsCommand
	UISettingsView                 = systemmanagement.UISettingsView
	VersionUpdateResponse          = systemmanagement.VersionUpdateResponse
)
