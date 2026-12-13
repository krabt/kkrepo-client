package securityscanning

import "time"

type sbomDocument []byte

func (document *sbomDocument) UnmarshalJSON(data []byte) error {
	*document = append((*document)[:0], data...)
	return nil
}

// ErrorResponse describes a scanning API error body.
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SecurityScanningCapability reports whether scanning is enabled.
type SecurityScanningCapability struct {
	DeploymentEnabled bool `json:"deploymentEnabled"`
}

// CursorPageBase contains cursor metadata shared by scanning pages.
type CursorPageBase struct {
	NextAfter  *int64  `json:"nextAfter"`
	NextCursor *string `json:"nextCursor"`
}

// RepositoryPage is a cursor page of scanning repositories.
type RepositoryPage struct {
	CursorPageBase
	Items []RepositoryView `json:"items"`
}

// TaskPage is a cursor page of scan tasks.
type TaskPage struct {
	CursorPageBase
	Items []TaskView `json:"items"`
}

// RunPage is a cursor page of scan runs.
type RunPage struct {
	CursorPageBase
	Items []RunView `json:"items"`
}

// FindingPage is a cursor page of findings.
type FindingPage struct {
	CursorPageBase
	Items []FindingView `json:"items"`
}

// FindingGroupPage is a cursor page of finding groups.
type FindingGroupPage struct {
	CursorPageBase
	Items []FindingGroupView `json:"items"`
}

// PolicyPage is a cursor page of policy revisions with latest-revision metadata.
type PolicyPage struct {
	CursorPageBase
	Items []PolicyView `json:"items"`
}

// ScanPolicyPage is a cursor page of policy options.
type ScanPolicyPage struct {
	CursorPageBase
	Items []ScanPolicy `json:"items"`
}

// WaiverPage is a cursor page of waiver views.
type WaiverPage struct {
	CursorPageBase
	Items []WaiverView `json:"items"`
}

// Overview contains scanner state and the visible repository summary.
type Overview struct {
	DeploymentEnabled   bool             `json:"deploymentEnabled"`
	Scanner             *ScannerSnapshot `json:"scanner"`
	MatchingScanner     *ScannerSnapshot `json:"matchingScanner"`
	ScannerStatus       ScannerStatus    `json:"scannerStatus"`
	Summary             ScanSummary      `json:"summary"`
	VisibleRepositories int              `json:"visibleRepositories"`
}

// ScannerStatus reports whether the scanner can currently process scans.
type ScannerStatus struct {
	Ready      bool    `json:"ready"`
	ReasonCode *string `json:"reasonCode"`
}

// ScannerSnapshot describes a scanner observation.
type ScannerSnapshot struct {
	ID                             *int64         `json:"id"`
	AdapterName                    *string        `json:"adapterName"`
	AdapterAPIVersion              *string        `json:"adapterApiVersion"`
	EngineName                     *string        `json:"engineName"`
	EngineVersion                  *string        `json:"engineVersion"`
	VulnerabilityDatabaseRevision  *string        `json:"vulnerabilityDatabaseRevision"`
	VulnerabilityDatabaseUpdatedAt *time.Time     `json:"vulnerabilityDatabaseUpdatedAt"`
	CapabilityDigest               *string        `json:"capabilityDigest"`
	SnapshotFingerprint            *string        `json:"snapshotFingerprint"`
	ObservedAt                     *time.Time     `json:"observedAt"`
	Ready                          bool           `json:"ready"`
	Details                        map[string]any `json:"details"`
}

// ScanSummary contains aggregate scan and vulnerability counts.
type ScanSummary struct {
	CandidateBacklog int64 `json:"candidateBacklog"`
	PendingTasks     int64 `json:"pendingTasks"`
	RunningTasks     int64 `json:"runningTasks"`
	FailedTasks      int64 `json:"failedTasks"`
	CompleteAssets   int64 `json:"completeAssets"`
	PartialAssets    int64 `json:"partialAssets"`
	StaleAssets      int64 `json:"staleAssets"`
	BlockedAssets    int64 `json:"blockedAssets"`
	CriticalFindings int64 `json:"criticalFindings"`
	HighFindings     int64 `json:"highFindings"`
}

// RepositoryView describes a repository and its scanning configuration.
type RepositoryView struct {
	ID             int64                `json:"id"`
	Name           string               `json:"name"`
	Format         string               `json:"format"`
	Type           string               `json:"type"`
	ProfileName    *string              `json:"profileName"`
	PolicyName     *string              `json:"policyName"`
	Config         RepositoryScanConfig `json:"config"`
	ResultValidity ScanResultValidity   `json:"resultValidity"`
	PolicyEnabled  bool                 `json:"policyEnabled"`
	CanConfigure   bool                 `json:"canConfigure"`
}

// RepositoryScanConfig is the persisted repository scan configuration.
type RepositoryScanConfig struct {
	RepositoryID        int64           `json:"repositoryId"`
	Enabled             bool            `json:"enabled"`
	ProfileID           int64           `json:"profileId"`
	ScanHostedContent   bool            `json:"scanHostedContent"`
	ScanProxyContent    bool            `json:"scanProxyContent"`
	EnforcementMode     EnforcementMode `json:"enforcementMode"`
	PendingAction       PolicyAction    `json:"pendingAction"`
	FailureAction       PolicyAction    `json:"failureAction"`
	PartialAction       PolicyAction    `json:"partialAction"`
	MaxResultAgeSeconds *int64          `json:"maxResultAgeSeconds"`
	PolicyID            *int64          `json:"policyId"`
	ConfigRevision      int64           `json:"configRevision"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
}

// RepositoryScanConfigCommand updates repository scanning configuration.
type RepositoryScanConfigCommand struct {
	Enabled             *bool           `json:"enabled,omitempty"`
	ProfileID           int64           `json:"profileId"`
	ScanHostedContent   *bool           `json:"scanHostedContent,omitempty"`
	ScanProxyContent    *bool           `json:"scanProxyContent,omitempty"`
	EnforcementMode     EnforcementMode `json:"enforcementMode,omitempty"`
	PendingAction       PolicyAction    `json:"pendingAction,omitempty"`
	FailureAction       PolicyAction    `json:"failureAction,omitempty"`
	PartialAction       PolicyAction    `json:"partialAction,omitempty"`
	MaxResultAgeSeconds *int64          `json:"maxResultAgeSeconds"`
	PolicyID            *int64          `json:"policyId"`
}

// ScanResultValidity describes the maximum age allowed for scan results.
type ScanResultValidity struct {
	MaxResultAgeSeconds *int64 `json:"maxResultAgeSeconds"`
	Source              string `json:"source"`
}

// TaskStatus is a scan task lifecycle state.
type TaskStatus string

// TaskView describes a security scanning task.
type TaskView struct {
	ID               int64      `json:"id"`
	RepositoryID     int64      `json:"repositoryId"`
	Repository       string     `json:"repository"`
	AssetID          *int64     `json:"assetId"`
	AssetPath        *string    `json:"assetPath"`
	BrowsePath       *string    `json:"browsePath"`
	BrowseRepository *string    `json:"browseRepository"`
	SubjectKind      string     `json:"subjectKind"`
	Stage            string     `json:"stage"`
	Reason           string     `json:"reason"`
	Priority         int        `json:"priority"`
	Status           TaskStatus `json:"status"`
	Attempts         int        `json:"attempts"`
	MaxAttempts      int        `json:"maxAttempts"`
	NextAttemptAt    *time.Time `json:"nextAttemptAt"`
	ClaimedBy        *string    `json:"claimedBy"`
	LeaseUntil       *time.Time `json:"leaseUntil"`
	LastErrorCode    *string    `json:"lastErrorCode"`
	LastErrorSummary *string    `json:"lastErrorSummary"`
	RequestedBy      *string    `json:"requestedBy"`
	RequestedAt      *time.Time `json:"requestedAt"`
	StartedAt        *time.Time `json:"startedAt"`
	FinishedAt       *time.Time `json:"finishedAt"`
	CanManage        bool       `json:"canManage"`
	CanRescan        bool       `json:"canRescan"`
}

// TaskMutationResult is returned when a task is retried or cancelled.
type TaskMutationResult struct {
	TaskID int64  `json:"taskId"`
	Status string `json:"status"`
}

// RescanResult is returned when an asset rescan is queued.
type RescanResult struct {
	TaskID int64 `json:"taskId"`
}

// RunView describes one scan run.
type RunView struct {
	ID                  int64      `json:"id"`
	TaskID              *int64     `json:"taskId"`
	SBOMID              int64      `json:"sbomId"`
	ScannerSnapshotID   int64      `json:"scannerSnapshotId"`
	Status              string     `json:"status"`
	Completeness        string     `json:"completeness"`
	FindingCount        int        `json:"findingCount"`
	FixableFindingCount int        `json:"fixableFindingCount"`
	CriticalCount       int        `json:"criticalCount"`
	HighCount           int        `json:"highCount"`
	MediumCount         int        `json:"mediumCount"`
	LowCount            int        `json:"lowCount"`
	UnknownCount        int        `json:"unknownCount"`
	MaxSeverity         Severity   `json:"maxSeverity"`
	CompletedAt         *time.Time `json:"completedAt"`
}

// Severity is a vulnerability severity.
type Severity string

// FindingView describes a vulnerability finding and its affected artifacts.
type FindingView struct {
	ID                    int64                 `json:"id"`
	ScanRunID             int64                 `json:"scanRunId"`
	Repositories          []string              `json:"repositories"`
	AffectedArtifacts     []FindingArtifactView `json:"affectedArtifacts"`
	AffectedArtifactCount int64                 `json:"affectedArtifactCount"`
	AdvisoryID            *string               `json:"advisoryId"`
	Aliases               []string              `json:"aliases"`
	DataSource            *string               `json:"dataSource"`
	PackageURL            *string               `json:"packageUrl"`
	PackageName           *string               `json:"packageName"`
	InstalledVersion      *string               `json:"installedVersion"`
	FixedVersions         []string              `json:"fixedVersions"`
	Severity              Severity              `json:"severity"`
	SeveritySource        *string               `json:"severitySource"`
	CVSSVector            *string               `json:"cvssVector"`
	CVSSScore             *float64              `json:"cvssScore"`
	Title                 *string               `json:"title"`
	PrimaryURL            *string               `json:"primaryUrl"`
	Locations             []string              `json:"locations"`
	SourceStatus          *string               `json:"sourceStatus"`
	ActiveWaiverCount     int                   `json:"activeWaiverCount"`
	ExpiredWaiverCount    int                   `json:"expiredWaiverCount"`
	WaiverTargetCount     int                   `json:"waiverTargetCount"`
	WaivedTargetCount     int                   `json:"waivedTargetCount"`
	CanCreateWaiver       bool                  `json:"canCreateWaiver"`
}

// FindingGroupBy identifies the dimension used to group findings.
type FindingGroupBy string

// FindingGroupView summarizes findings for a package or artifact group.
type FindingGroupView struct {
	PackageName       *string  `json:"packageName"`
	InstalledVersion  *string  `json:"installedVersion"`
	ArtifactFormat    *string  `json:"artifactFormat"`
	ArtifactNamespace *string  `json:"artifactNamespace"`
	ArtifactName      *string  `json:"artifactName"`
	ArtifactVersion   *string  `json:"artifactVersion"`
	MaxSeverity       Severity `json:"maxSeverity"`
	FindingCount      int64    `json:"findingCount"`
	AdvisoryCount     int64    `json:"advisoryCount"`
	ArtifactCount     int64    `json:"artifactCount"`
	CriticalCount     int64    `json:"criticalCount"`
	HighCount         int64    `json:"highCount"`
	MediumCount       int64    `json:"mediumCount"`
	LowCount          int64    `json:"lowCount"`
	OtherCount        int64    `json:"otherCount"`
}

// FindingArtifactPage is a cursor page of artifacts associated with a finding.
type FindingArtifactPage struct {
	Items            []FindingArtifactView `json:"items"`
	NextRepositoryID *int64                `json:"nextRepositoryId"`
	NextAssetID      *int64                `json:"nextAssetId"`
}

// FindingArtifactView identifies an affected artifact in a repository.
type FindingArtifactView struct {
	RepositoryID       int64  `json:"repositoryId"`
	Repository         string `json:"repository"`
	SourceRepositoryID int64  `json:"sourceRepositoryId"`
	SourceRepository   string `json:"sourceRepository"`
	AssetID            int64  `json:"assetId"`
	AssetPath          string `json:"assetPath"`
	BrowsePath         string `json:"browsePath"`
}

// FindingWaiverContext describes targets that a finding waiver would affect.
type FindingWaiverContext struct {
	FindingID         int64          `json:"findingId"`
	AdvisoryID        *string        `json:"advisoryId"`
	PackageURL        *string        `json:"packageUrl"`
	PackageName       *string        `json:"packageName"`
	InstalledVersion  *string        `json:"installedVersion"`
	Severity          Severity       `json:"severity"`
	TargetCount       int            `json:"targetCount"`
	WaivedTargetCount int            `json:"waivedTargetCount"`
	Targets           []WaiverTarget `json:"targets"`
}

// FindingWaiverDetail describes waivers associated with one finding.
type FindingWaiverDetail struct {
	FindingID          int64        `json:"findingId"`
	AdvisoryID         *string      `json:"advisoryId"`
	PackageName        *string      `json:"packageName"`
	PackageURL         *string      `json:"packageUrl"`
	ActiveWaiverCount  int          `json:"activeWaiverCount"`
	ExpiredWaiverCount int          `json:"expiredWaiverCount"`
	Waivers            []WaiverView `json:"waivers"`
}

// WaiverTarget identifies a repository asset affected by a waiver.
type WaiverTarget struct {
	RepositoryID int64  `json:"repositoryId"`
	Repository   string `json:"repository"`
	AssetID      int64  `json:"assetId"`
	AssetPath    string `json:"assetPath"`
}

// AssetDetail describes an asset and its scan state.
type AssetDetail struct {
	ID           int64                `json:"id"`
	RepositoryID int64                `json:"repositoryId"`
	Repository   string               `json:"repository"`
	Path         string               `json:"path"`
	Format       string               `json:"format"`
	Kind         string               `json:"kind"`
	ContentType  *string              `json:"contentType"`
	Size         *int64               `json:"size"`
	SHA256       *string              `json:"sha256"`
	Candidate    *ScanCandidate       `json:"candidate"`
	States       []AssetSecurityState `json:"states"`
}

// ScanCandidate describes queued content awaiting scanning.
type ScanCandidate struct {
	AssetID            int64      `json:"assetId"`
	AssetBlobID        *int64     `json:"assetBlobId"`
	ContentGeneration  int64      `json:"contentGeneration"`
	EnqueuedGeneration int64      `json:"enqueuedGeneration"`
	ChangedAt          *time.Time `json:"changedAt"`
	UpdatedAt          *time.Time `json:"updatedAt"`
}

// AssetSecurityState describes a profile's latest security result for an asset.
type AssetSecurityState struct {
	AssetID             int64          `json:"assetId"`
	ProfileID           int64          `json:"profileId"`
	ContentGeneration   int64          `json:"contentGeneration"`
	SubjectIdentityHash *string        `json:"subjectIdentityHash"`
	LatestScanRunID     *int64         `json:"latestScanRunId"`
	ScanState           string         `json:"scanState"`
	ScanCompleteness    string         `json:"scanCompleteness"`
	InventoryComplete   bool           `json:"inventoryComplete"`
	MaxSeverity         Severity       `json:"maxSeverity"`
	FindingCounts       map[string]int `json:"findingCounts"`
	PolicyID            *int64         `json:"policyId"`
	PolicyRevision      *int64         `json:"policyRevision"`
	PolicyDecision      string         `json:"policyDecision"`
	PolicyReasonCode    *string        `json:"policyReasonCode"`
	StaleAt             *time.Time     `json:"staleAt"`
	LastEvaluatedAt     *time.Time     `json:"lastEvaluatedAt"`
	Version             int64          `json:"version"`
}

// ScanPolicy is one immutable security scanning policy revision.
type ScanPolicy struct {
	ID                       *int64     `json:"id"`
	Name                     string     `json:"name"`
	Enabled                  bool       `json:"enabled"`
	BlockSeverity            Severity   `json:"blockSeverity"`
	OnlyFixable              bool       `json:"onlyFixable"`
	BlockUnknownSeverity     bool       `json:"blockUnknownSeverity"`
	RequireCompleteInventory bool       `json:"requireCompleteInventory"`
	MaxResultAgeSeconds      *int64     `json:"maxResultAgeSeconds"`
	RequiredPlatforms        []string   `json:"requiredPlatforms"`
	Revision                 int64      `json:"revision"`
	CreatedBy                *string    `json:"createdBy"`
	CreatedAt                *time.Time `json:"createdAt"`
	UpdatedAt                *time.Time `json:"updatedAt"`
}

// PolicyView adds latest-revision metadata to a policy.
type PolicyView struct {
	ScanPolicy
	LatestRevision bool `json:"latestRevision"`
}

// PolicyCommand contains a replacement policy configuration.
type PolicyCommand struct {
	Name                     string   `json:"name,omitempty"`
	Enabled                  *bool    `json:"enabled,omitempty"`
	BlockSeverity            Severity `json:"blockSeverity,omitempty"`
	OnlyFixable              *bool    `json:"onlyFixable,omitempty"`
	BlockUnknownSeverity     *bool    `json:"blockUnknownSeverity,omitempty"`
	RequireCompleteInventory *bool    `json:"requireCompleteInventory,omitempty"`
	MaxResultAgeSeconds      *int64   `json:"maxResultAgeSeconds"`
	RequiredPlatforms        []string `json:"requiredPlatforms,omitempty"`
}

// CreatePolicyCommand contains the required name and initial policy configuration.
type CreatePolicyCommand struct {
	PolicyCommand
	Name string `json:"name"`
}

// EnforcementMode controls whether repository policy is audited or enforced.
type EnforcementMode string

// PolicyAction is the action taken when a scan condition is encountered.
type PolicyAction string

// WaiverScopeType identifies a waiver's scope.
type WaiverScopeType string

// WaiverCommand creates a finding, asset, repository, or global waiver.
type WaiverCommand struct {
	ScopeType        *string        `json:"scopeType,omitempty"`
	RepositoryID     *int64         `json:"repositoryId,omitempty"`
	AssetID          *int64         `json:"assetId,omitempty"`
	FindingID        *int64         `json:"findingId,omitempty"`
	AdvisorySelector *string        `json:"advisorySelector,omitempty"`
	PackageSelector  *string        `json:"packageSelector,omitempty"`
	Selector         map[string]any `json:"selector,omitempty"`
	Reason           string         `json:"reason"`
	PolicyID         *int64         `json:"policyId,omitempty"`
	PolicyRevision   *int64         `json:"policyRevision,omitempty"`
	ExpiresAt        *time.Time     `json:"expiresAt,omitempty"`
}

// ScanWaiver is a persisted waiver.
type ScanWaiver struct {
	ID               *int64          `json:"id"`
	ScopeType        WaiverScopeType `json:"scopeType"`
	RepositoryID     *int64          `json:"repositoryId"`
	AssetID          *int64          `json:"assetId"`
	FindingID        *int64          `json:"findingId"`
	AdvisorySelector *string         `json:"advisorySelector"`
	PackageSelector  *string         `json:"packageSelector"`
	Selector         map[string]any  `json:"selector"`
	Reason           string          `json:"reason"`
	PolicyID         *int64          `json:"policyId"`
	PolicyRevision   *int64          `json:"policyRevision"`
	CreatedBy        *string         `json:"createdBy"`
	ApprovedBy       *string         `json:"approvedBy"`
	ExpiresAt        *time.Time      `json:"expiresAt"`
	CreatedAt        *time.Time      `json:"createdAt"`
	UpdatedAt        *time.Time      `json:"updatedAt"`
}

// WaiverView describes a waiver in a list or finding detail.
type WaiverView struct {
	ID               *int64          `json:"id"`
	Active           bool            `json:"active"`
	ScopeType        WaiverScopeType `json:"scopeType"`
	RepositoryID     *int64          `json:"repositoryId"`
	Repository       *string         `json:"repository"`
	AssetID          *int64          `json:"assetId"`
	AssetPath        *string         `json:"assetPath"`
	AdvisorySelector *string         `json:"advisorySelector"`
	PackageSelector  *string         `json:"packageSelector"`
	Exception        *string         `json:"exception"`
	Reason           string          `json:"reason"`
	PolicyID         *int64          `json:"policyId"`
	PolicyRevision   *int64          `json:"policyRevision"`
	CreatedBy        *string         `json:"createdBy"`
	ApprovedBy       *string         `json:"approvedBy"`
	ExpiresAt        *time.Time      `json:"expiresAt"`
	CreatedAt        *time.Time      `json:"createdAt"`
	CanDelete        bool            `json:"canDelete"`
}

// PackageWaiverCommand creates waivers for a package and optional version.
type PackageWaiverCommand struct {
	PackageName      string     `json:"packageName"`
	InstalledVersion *string    `json:"installedVersion,omitempty"`
	RepositoryID     *int64     `json:"repositoryId,omitempty"`
	Reason           string     `json:"reason"`
	ExpiresAt        *time.Time `json:"expiresAt,omitempty"`
	ReplaceWaiverIDs []int64    `json:"replaceWaiverIds,omitempty"`
	PackageURLs      []string   `json:"packageUrls,omitempty"`
}

// PackageWaiverRepository identifies a repository containing the package.
type PackageWaiverRepository struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// PackageWaiverContext previews repositories and existing waivers for a package.
type PackageWaiverContext struct {
	PackageName       string                    `json:"packageName"`
	InstalledVersion  *string                   `json:"installedVersion"`
	Repositories      []PackageWaiverRepository `json:"repositories"`
	CanWaiveGlobally  bool                      `json:"canWaiveGlobally"`
	RepositoryID      *int64                    `json:"repositoryId"`
	PackageURLs       []string                  `json:"packageUrls"`
	MissingPackageURL bool                      `json:"missingPackageUrl"`
	ReplacedWaivers   []WaiverView              `json:"replacedWaivers"`
}

// PackageWaiverResult contains created waivers and those replaced by the request.
type PackageWaiverResult struct {
	Created  []ScanWaiver `json:"created"`
	Replaced []ScanWaiver `json:"replaced"`
}
