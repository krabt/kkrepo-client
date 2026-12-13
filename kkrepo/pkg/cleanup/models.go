package cleanup

import "time"

// CleanupError is the API error response for cleanup operations.
type CleanupError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CleanupPolicyRevisionConflict describes an optimistic policy revision conflict.
type CleanupPolicyRevisionConflict struct {
	Code            string `json:"code"`
	Message         string `json:"message"`
	PolicyID        int64  `json:"policyId"`
	CurrentRevision int64  `json:"currentRevision"`
}

// CleanupProtectionConflict describes an optimistic protection update conflict.
type CleanupProtectionConflict struct {
	Code             string    `json:"code"`
	Message          string    `json:"message"`
	ProtectionID     int64     `json:"protectionId"`
	CurrentUpdatedAt time.Time `json:"currentUpdatedAt"`
}

// CleanupFormatCapability describes supported cleanup operations for a format.
type CleanupFormatCapability struct {
	Format                  string `json:"format"`
	TryRunSupported         bool   `json:"tryRunSupported"`
	RetainCountSupported    bool   `json:"retainCountSupported"`
	LastDownloadedSupported bool   `json:"lastDownloadedSupported"`
	ExecuteSupported        bool   `json:"executeSupported"`
	ReleaseTypeSupported    bool   `json:"releaseTypeSupported"`
}

// CreateCleanupPolicyRequest contains a new policy's configuration.
type CreateCleanupPolicyRequest struct {
	CleanupPolicyRequest
}

// UpdateCleanupPolicyRequest contains a replacement policy configuration.
type UpdateCleanupPolicyRequest struct {
	CleanupPolicyRequest
	Revision int64 `json:"revision"`
}

// CleanupCriteria is one of the supported format-specific criteria objects.
type CleanupCriteria any

// StandardCleanupCriteria contains general cleanup filters.
type StandardCleanupCriteria struct {
	Pattern                     *string `json:"pattern,omitempty"`
	PatternType                 *string `json:"patternType,omitempty"`
	PublishedOlderThanDays      *int    `json:"publishedOlderThanDays,omitempty"`
	LastDownloadedOlderThanDays *int    `json:"lastDownloadedOlderThanDays,omitempty"`
	RetainCount                 *int    `json:"retainCount,omitempty"`
	ReleaseType                 *string `json:"releaseType,omitempty"`
	TagPattern                  *string `json:"tagPattern,omitempty"`
	ProtectedTagPattern         *string `json:"protectedTagPattern,omitempty"`
}

// ScopedCleanupCriteria applies standard cleanup filters to a component scope.
type ScopedCleanupCriteria struct {
	Mode                        string  `json:"mode"`
	Pattern                     *string `json:"pattern,omitempty"`
	PatternType                 *string `json:"patternType,omitempty"`
	PublishedOlderThanDays      *int    `json:"publishedOlderThanDays,omitempty"`
	LastDownloadedOlderThanDays *int    `json:"lastDownloadedOlderThanDays,omitempty"`
	RetainCount                 *int    `json:"retainCount,omitempty"`
	ReleaseType                 *string `json:"releaseType,omitempty"`
	TagPattern                  *string `json:"tagPattern,omitempty"`
	ProtectedTagPattern         *string `json:"protectedTagPattern,omitempty"`
}

// MavenSnapshotCleanupCriteria configures cleanup for Maven snapshot builds.
type MavenSnapshotCleanupCriteria struct {
	Mode     string                `json:"mode"`
	Snapshot MavenSnapshotCriteria `json:"snapshot"`
}

// MavenSnapshotCriteria contains retention filters for snapshot builds.
type MavenSnapshotCriteria struct {
	Pattern                     *string `json:"pattern,omitempty"`
	PatternType                 *string `json:"patternType,omitempty"`
	PublishedOlderThanDays      *int    `json:"publishedOlderThanDays,omitempty"`
	LastDownloadedOlderThanDays *int    `json:"lastDownloadedOlderThanDays,omitempty"`
	RetainCount                 int     `json:"retainCount"`
}

// CleanupPolicyRequest contains policy settings shared by create and update.
type CleanupPolicyRequest struct {
	Name                     string                  `json:"name"`
	Format                   string                  `json:"format"`
	Notes                    *string                 `json:"notes,omitempty"`
	Criteria                 CleanupCriteria         `json:"criteria"`
	RepositoryIDs            []int64                 `json:"repositoryIds"`
	ScanLimitPerRepository   *int                    `json:"scanLimitPerRepository,omitempty"`
	DeleteLimitPerRepository *int                    `json:"deleteLimitPerRepository,omitempty"`
	Schedule                 *CleanupScheduleCommand `json:"schedule,omitempty"`
}

// CleanupScheduleCommand defines a schedule to preview or attach to a policy.
type CleanupScheduleCommand struct {
	CronExpression string `json:"cronExpression"`
	TimeZone       string `json:"timeZone"`
	Enabled        *bool  `json:"enabled,omitempty"`
}

// CleanupSchedule is a policy's persisted schedule.
type CleanupSchedule struct {
	PolicyID       int64      `json:"policyId"`
	CronExpression string     `json:"cronExpression"`
	TimeZone       string     `json:"timeZone"`
	Enabled        bool       `json:"enabled"`
	NextRunAt      *time.Time `json:"nextRunAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

// CleanupSchedulePreview contains the next scheduled run times.
type CleanupSchedulePreview struct {
	CronExpression string      `json:"cronExpression"`
	TimeZone       string      `json:"timeZone"`
	EvaluatedAt    time.Time   `json:"evaluatedAt"`
	NextRuns       []time.Time `json:"nextRuns"`
}

// CleanupPolicy is the persisted policy configuration.
type CleanupPolicy struct {
	ID                       int64          `json:"id"`
	Name                     string         `json:"name"`
	Format                   string         `json:"format"`
	Notes                    *string        `json:"notes"`
	Criteria                 map[string]any `json:"criteria"`
	Revision                 int64          `json:"revision"`
	State                    string         `json:"state"`
	ScanLimitPerRepository   int            `json:"scanLimitPerRepository"`
	DeleteLimitPerRepository int            `json:"deleteLimitPerRepository"`
	CreatedAt                time.Time      `json:"createdAt"`
	UpdatedAt                time.Time      `json:"updatedAt"`
}

// CleanupTargetRepository describes a repository targeted by a policy.
type CleanupTargetRepository struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Format string `json:"format"`
	Type   string `json:"type"`
	Online bool   `json:"online"`
}

// CleanupPolicyView combines a policy with its targets and capability.
type CleanupPolicyView struct {
	Policy       CleanupPolicy             `json:"policy"`
	Repositories []CleanupTargetRepository `json:"repositories"`
	Schedule     *CleanupSchedule          `json:"schedule"`
	Capability   CleanupFormatCapability   `json:"capability"`
}

// CleanupPolicyPage is a page of cleanup policies.
type CleanupPolicyPage struct {
	Items     []CleanupPolicyView `json:"items"`
	NextAfter *int64              `json:"nextAfter"`
}

// CleanupRunCommand requests a try run or cleanup execution.
type CleanupRunCommand struct {
	Mode                   string `json:"mode"`
	ExpectedPolicyRevision int64  `json:"expectedPolicyRevision"`
	ScanLimitPerRepository *int   `json:"scanLimitPerRepository,omitempty"`
}

// CleanupRunPage is a page of cleanup runs.
type CleanupRunPage struct {
	Items      []CleanupRun `json:"items"`
	NextBefore *int64       `json:"nextBefore"`
}

// CleanupRun is a persisted cleanup run summary.
type CleanupRun struct {
	ID                       int64            `json:"id"`
	PolicyID                 int64            `json:"policyId"`
	PolicyRevision           int64            `json:"policyRevision"`
	Mode                     string           `json:"mode"`
	TriggerKind              string           `json:"triggerKind"`
	State                    string           `json:"state"`
	CancelRequested          bool             `json:"cancelRequested"`
	RequestedBy              *string          `json:"requestedBy"`
	ScheduledFor             *string          `json:"scheduledFor"`
	ScanLimitPerRepository   int              `json:"scanLimitPerRepository"`
	DeleteLimitPerRepository int              `json:"deleteLimitPerRepository"`
	CriteriaSnapshot         map[string]any   `json:"criteriaSnapshot"`
	RepositorySnapshot       []map[string]any `json:"repositorySnapshot"`
	ScannedSubjects          int64            `json:"scannedSubjects"`
	MatchedSubjects          int64            `json:"matchedSubjects"`
	WouldDeleteSubjects      int64            `json:"wouldDeleteSubjects"`
	DeletedSubjects          int64            `json:"deletedSubjects"`
	FailedSubjects           int64            `json:"failedSubjects"`
	TruncatedRepositories    int              `json:"truncatedRepositories"`
	ErrorSummary             *string          `json:"errorSummary"`
	StartedAt                *time.Time       `json:"startedAt"`
	CompletedAt              *time.Time       `json:"completedAt"`
	CancelledAt              *time.Time       `json:"cancelledAt"`
	CreatedAt                time.Time        `json:"createdAt"`
	UpdatedAt                time.Time        `json:"updatedAt"`
}

// CleanupRunRepository contains progress for one repository in a run.
type CleanupRunRepository struct {
	ID                  int64      `json:"id"`
	RunID               int64      `json:"runId"`
	RepositoryID        int64      `json:"repositoryId"`
	RepositoryName      string     `json:"repositoryName"`
	Format              string     `json:"format"`
	RepositoryType      string     `json:"repositoryType"`
	State               string     `json:"state"`
	ScanBudget          *int       `json:"scanBudget"`
	AttemptCount        int        `json:"attemptCount"`
	MaxAttempts         int        `json:"maxAttempts"`
	NextAttemptAt       *time.Time `json:"nextAttemptAt"`
	LeaseOwner          *string    `json:"leaseOwner"`
	LeaseUntil          *time.Time `json:"leaseUntil"`
	LastHeartbeatAt     *time.Time `json:"lastHeartbeatAt"`
	FencingToken        int64      `json:"fencingToken"`
	LastErrorCode       *string    `json:"lastErrorCode"`
	ScannedSubjects     int64      `json:"scannedSubjects"`
	MatchedSubjects     int64      `json:"matchedSubjects"`
	WouldDeleteSubjects int64      `json:"wouldDeleteSubjects"`
	DeletedSubjects     int64      `json:"deletedSubjects"`
	FailedSubjects      int64      `json:"failedSubjects"`
	Truncated           bool       `json:"truncated"`
	ErrorSummary        *string    `json:"errorSummary"`
	StartedAt           *time.Time `json:"startedAt"`
	CompletedAt         *time.Time `json:"completedAt"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
}

// CleanupRunItem is a persisted cleanup decision for one subject.
type CleanupRunItem struct {
	ID                    int64          `json:"id"`
	RunRepositoryID       int64          `json:"runRepositoryId"`
	SubjectKind           string         `json:"subjectKind"`
	SubjectKey            string         `json:"subjectKey"`
	SubjectKeyHash        *string        `json:"subjectKeyHash"`
	FamilyKey             string         `json:"familyKey"`
	DisplayName           string         `json:"displayName"`
	Version               *string        `json:"version"`
	DeletePath            *string        `json:"deletePath"`
	LastDownloadedAt      *time.Time     `json:"lastDownloadedAt"`
	PublishedAt           *time.Time     `json:"publishedAt"`
	AssetCount            int            `json:"assetCount"`
	EstimatedBytes        int64          `json:"estimatedBytes"`
	ExpectedContentToken  *string        `json:"expectedContentToken"`
	ExpectedUsageRevision int64          `json:"expectedUsageRevision"`
	ProtectionID          *int64         `json:"protectionId"`
	EvaluatedAt           time.Time      `json:"evaluatedAt"`
	Decision              string         `json:"decision"`
	Reason                map[string]any `json:"reason"`
	ErrorSummary          *string        `json:"errorSummary"`
	CreatedAt             time.Time      `json:"createdAt"`
	UpdatedAt             time.Time      `json:"updatedAt"`
}

// CleanupRunView combines a run with repository progress.
type CleanupRunView struct {
	Run          CleanupRun             `json:"run"`
	Repositories []CleanupRunRepository `json:"repositories"`
}

// CleanupRunDetailView includes bounded decision items grouped by repository.
type CleanupRunDetailView struct {
	Run               CleanupRun                  `json:"run"`
	Repositories      []CleanupRunRepository      `json:"repositories"`
	ItemsByRepository map[string][]CleanupRunItem `json:"itemsByRepository"`
}

// CreateCleanupProtectionRequest creates a durable cleanup protection.
type CreateCleanupProtectionRequest struct {
	CleanupProtectionCommand
}

// UpdateCleanupProtectionRequest updates a protection using an optimistic token.
type UpdateCleanupProtectionRequest struct {
	CleanupProtectionCommand
	ExpectedUpdatedAt time.Time `json:"expectedUpdatedAt"`
}

// CleanupProtectionCommand contains the protection configuration.
type CleanupProtectionCommand struct {
	Scope        string     `json:"scope"`
	RepositoryID *int64     `json:"repositoryId,omitempty"`
	SubjectKind  *string    `json:"subjectKind,omitempty"`
	SubjectKey   *string    `json:"subjectKey,omitempty"`
	Source       string     `json:"source"`
	ExternalID   *string    `json:"externalId,omitempty"`
	Reason       string     `json:"reason"`
	Enabled      *bool      `json:"enabled,omitempty"`
	ExpiresAt    *time.Time `json:"expiresAt,omitempty"`
	FreshUntil   *time.Time `json:"freshUntil,omitempty"`
}

// CleanupProtectionView is a persisted cleanup protection.
type CleanupProtectionView struct {
	ID           int64      `json:"id"`
	Scope        string     `json:"scope"`
	RepositoryID *int64     `json:"repositoryId"`
	SubjectKind  *string    `json:"subjectKind"`
	SubjectKey   *string    `json:"subjectKey"`
	Source       string     `json:"source"`
	ExternalID   *string    `json:"externalId"`
	Reason       string     `json:"reason"`
	Enabled      bool       `json:"enabled"`
	ExpiresAt    *time.Time `json:"expiresAt"`
	FreshUntil   *time.Time `json:"freshUntil"`
	CreatedBy    string     `json:"createdBy"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}
