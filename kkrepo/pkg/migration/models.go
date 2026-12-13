package migration

import "time"

// ErrorResponse describes a migration request error.
type ErrorResponse struct {
	Status  int    `json:"status"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

// NexusMigrationCommand contains source Nexus connection details.
type NexusMigrationCommand struct {
	SourceBaseURL      string  `json:"sourceBaseUrl"`
	SourceUsername     string  `json:"sourceUsername,omitempty"`
	SourcePassword     string  `json:"sourcePassword,omitempty"`
	Username           string  `json:"username,omitempty"`
	Password           string  `json:"password,omitempty"`
	SourceNexusVersion *string `json:"sourceNexusVersion,omitempty"`
	DryRun             *bool   `json:"dryRun,omitempty"`
}

// NexusMigrationPreflight summarizes source inventory and migration support.
type NexusMigrationPreflight struct {
	BlobStores                 int                            `json:"blobStores"`
	Repositories               int                            `json:"repositories"`
	SupportedRepositories      int                            `json:"supportedRepositories"`
	UnsupportedRepositories    int                            `json:"unsupportedRepositories"`
	BlobStorePlans             []BlobStoreMigrationPlan       `json:"blobStorePlans"`
	RepositoriesToMigrate      []RepositoryMigrationPlan      `json:"repositoriesToMigrate"`
	Unsupported                []UnsupportedRepository        `json:"unsupported"`
	GroupRepositories          []GroupRepositoryMigrationPlan `json:"groupRepositories"`
	ProxyRemoteRisks           []ProxyRemoteRisk              `json:"proxyRemoteRisks"`
	Security                   NexusSecurityPreflight         `json:"security"`
	Users                      int                            `json:"users"`
	PasswordResetRequiredUsers []string                       `json:"passwordResetRequiredUsers"`
	Warnings                   []string                       `json:"warnings"`
	SourceProfile              NexusSourceProfile             `json:"sourceProfile"`
	MigrationPlan              NexusMigrationPlan             `json:"migrationPlan"`
	RoutingRules               RoutingRuleMigrationPlan       `json:"routingRules"`
}

// BlobStoreMigrationPlan describes a source-to-target blob store mapping.
type BlobStoreMigrationPlan struct {
	SourceName     string  `json:"sourceName"`
	SourceType     string  `json:"sourceType"`
	TargetName     string  `json:"targetName"`
	TargetType     string  `json:"targetType"`
	TargetEndpoint *string `json:"targetEndpoint"`
	TargetRegion   *string `json:"targetRegion"`
	TargetBucket   *string `json:"targetBucket"`
	TargetPrefix   *string `json:"targetPrefix"`
}

// RepositoryMigrationPlan describes a repository selected for metadata migration.
type RepositoryMigrationPlan struct {
	Name          string  `json:"name"`
	Format        string  `json:"format"`
	Type          string  `json:"type"`
	Recipe        *string `json:"recipe"`
	BlobStoreName *string `json:"blobStoreName"`
	Online        bool    `json:"online"`
	RemoteURL     *string `json:"remoteUrl"`
}

// UnsupportedRepository describes a repository that cannot be migrated.
type UnsupportedRepository struct {
	Name   string  `json:"name"`
	Format *string `json:"format"`
	Type   *string `json:"type"`
	Reason string  `json:"reason"`
}

// GroupRepositoryMigrationPlan describes a repository group and its members.
type GroupRepositoryMigrationPlan struct {
	Repository string   `json:"repository"`
	Format     string   `json:"format"`
	Members    []string `json:"members"`
}

// ProxyRemoteRisk describes a remote URL that needs review before migration.
type ProxyRemoteRisk struct {
	Repository string  `json:"repository"`
	Format     string  `json:"format"`
	RemoteURL  *string `json:"remoteUrl"`
	Status     string  `json:"status"`
}

// NexusSecurityPreflight summarizes source security objects and reports.
type NexusSecurityPreflight struct {
	ContentSelectors       int                           `json:"contentSelectors"`
	Privileges             int                           `json:"privileges"`
	Roles                  int                           `json:"roles"`
	Users                  int                           `json:"users"`
	UserRoleMappings       int                           `json:"userRoleMappings"`
	Realms                 int                           `json:"realms"`
	APIKeys                int                           `json:"apiKeys"`
	RepositoryTargets      int                           `json:"repositoryTargets"`
	Anonymous              *SecurityAnonymousPlan        `json:"anonymous"`
	UserDetails            []SecurityUserPlan            `json:"userDetails"`
	RoleDetails            []SecurityRolePlan            `json:"roleDetails"`
	UserRoleMappingDetails []SecurityUserRoleMappingPlan `json:"userRoleMappingDetails"`
	APIKeyDetails          []SecurityAPIKeyPlan          `json:"apiKeyDetails"`
	ContentSelectorDetails []SecurityContentSelectorPlan `json:"contentSelectorDetails"`
	RealmOrder             []string                      `json:"realmOrder"`
	UserTokens             NexusUserTokenReport          `json:"userTokens"`
}

// SecurityAnonymousPlan describes anonymous access configuration.
type SecurityAnonymousPlan struct {
	Enabled    bool    `json:"enabled"`
	UserSource *string `json:"userSource"`
	UserID     *string `json:"userId"`
	RealmName  *string `json:"realmName"`
}

// SecurityUserPlan describes a source user without exposing password hashes.
type SecurityUserPlan struct {
	Source              string  `json:"source"`
	UserID              string  `json:"userId"`
	Status              *string `json:"status"`
	Email               *string `json:"email"`
	PasswordHashPresent bool    `json:"passwordHashPresent"`
}

// SecurityRolePlan describes a source role.
type SecurityRolePlan struct {
	ID         string   `json:"id"`
	Source     string   `json:"source"`
	Name       string   `json:"name"`
	ReadOnly   bool     `json:"readOnly"`
	Privileges []string `json:"privileges"`
	ChildRoles []string `json:"childRoles"`
}

// SecurityUserRoleMappingPlan describes role assignments for a source user.
type SecurityUserRoleMappingPlan struct {
	Source string   `json:"source"`
	UserID string   `json:"userId"`
	Roles  []string `json:"roles"`
}

// SecurityAPIKeyPlan describes a source API key without exposing its raw key.
type SecurityAPIKeyPlan struct {
	Domain        *string `json:"domain"`
	OwnerSource   *string `json:"ownerSource"`
	OwnerUserID   *string `json:"ownerUserId"`
	DisplayName   *string `json:"displayName"`
	Status        *string `json:"status"`
	RawKeyPresent bool    `json:"rawKeyPresent"`
}

// SecurityContentSelectorPlan describes a source content selector.
type SecurityContentSelectorPlan struct {
	Name       string  `json:"name"`
	Type       *string `json:"type"`
	Format     *string `json:"format"`
	Expression *string `json:"expression"`
}

// NexusUserTokenReport summarizes source user-token migration information.
type NexusUserTokenReport struct {
	Tokens                      int      `json:"tokens"`
	Owners                      []string `json:"owners"`
	LegacyTableTokens           int      `json:"legacyTableTokens"`
	LegacyTableOwners           []string `json:"legacyTableOwners"`
	LegacyTableOwnersUnverified bool     `json:"legacyTableOwnersUnverified"`
	LegacyTableUnreadable       bool     `json:"legacyTableUnreadable"`
	Message                     *string  `json:"message"`
}

// NexusSourceProfile records discovered capabilities of the source server.
type NexusSourceProfile struct {
	NexusVersion       *string                   `json:"nexusVersion"`
	ProbedAt           *time.Time                `json:"probedAt"`
	ScriptAPI          map[string]any            `json:"scriptApi"`
	MetadataEngine     string                    `json:"metadataEngine"`
	RepositoryModel    string                    `json:"repositoryModel"`
	SecurityModel      string                    `json:"securityModel"`
	BlobModel          map[string]any            `json:"blobModel"`
	Repositories       []map[string]any          `json:"repositories"`
	FormatCapabilities map[string]map[string]any `json:"formatCapabilities"`
	Warnings           []string                  `json:"warnings"`
}

// NexusMigrationPlan contains the source-to-target migration plan.
type NexusMigrationPlan struct {
	Adapter       string                   `json:"adapter"`
	ProfileHash   string                   `json:"profileHash"`
	PlanHash      string                   `json:"planHash"`
	Items         []NexusMigrationPlanItem `json:"items"`
	Warnings      []string                 `json:"warnings"`
	ManualActions []string                 `json:"manualActions"`
}

// NexusMigrationPlanItem describes migration support for one area.
type NexusMigrationPlanItem struct {
	Area          string   `json:"area"`
	Name          *string  `json:"name"`
	Format        *string  `json:"format"`
	Type          *string  `json:"type"`
	Status        string   `json:"status"`
	SourceAdapter *string  `json:"sourceAdapter"`
	FormatAdapter *string  `json:"formatAdapter"`
	ReadMode      *string  `json:"readMode"`
	WriteMode     *string  `json:"writeMode"`
	ChecksumMode  *string  `json:"checksumMode"`
	ResumeKey     *string  `json:"resumeKey"`
	Reasons       []string `json:"reasons"`
	Warnings      []string `json:"warnings"`
}

// RoutingRuleMigrationPlan contains rules, bindings, and validation information.
type RoutingRuleMigrationPlan struct {
	Rules    []RoutingRuleDefinition `json:"rules"`
	Bindings []RoutingRuleBinding    `json:"bindings"`
	Errors   []string                `json:"errors"`
	Checksum string                  `json:"checksum"`
}

// RoutingRuleDefinition is a routing rule discovered in Nexus.
type RoutingRuleDefinition struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Mode        string   `json:"mode"`
	Matchers    []string `json:"matchers"`
}

// RoutingRuleBinding links a repository to a routing rule.
type RoutingRuleBinding struct {
	Repository string `json:"repository"`
	Rule       string `json:"rule"`
}

// NexusMigrationResult describes metadata migration and post-migration validation.
type NexusMigrationResult struct {
	JobID                      int64                    `json:"jobId"`
	Status                     string                   `json:"status"`
	DryRun                     bool                     `json:"dryRun"`
	Preflight                  NexusMigrationPreflight  `json:"preflight"`
	Config                     ConfigMigrationCounts    `json:"config"`
	APISecurity                SecurityMigrationCounts  `json:"apiSecurity"`
	PasswordResetRequiredUsers []string                 `json:"passwordResetRequiredUsers"`
	Validation                 NexusMigrationValidation `json:"validation"`
}

// ConfigMigrationCounts contains migrated repository configuration counts.
type ConfigMigrationCounts struct {
	BlobStores              int `json:"blobStores"`
	Repositories            int `json:"repositories"`
	UnsupportedRepositories int `json:"unsupportedRepositories"`
	ProxyRepositories       int `json:"proxyRepositories"`
	GroupRepositories       int `json:"groupRepositories"`
	RoutingRules            int `json:"routingRules"`
	RoutingRuleBindings     int `json:"routingRuleBindings"`
}

// SecurityMigrationCounts contains migrated security object counts.
type SecurityMigrationCounts struct {
	ContentSelectors int `json:"contentSelectors"`
	Privileges       int `json:"privileges"`
	Roles            int `json:"roles"`
	Users            int `json:"users"`
	UserRoleMappings int `json:"userRoleMappings"`
	Realms           int `json:"realms"`
	APIKeys          int `json:"apiKeys"`
	AnonymousConfigs int `json:"anonymousConfigs"`
}

// NexusMigrationValidation contains the result of post-migration checks.
type NexusMigrationValidation struct {
	Failed        bool              `json:"failed"`
	ManualActions []string          `json:"manualActions"`
	Checks        []ValidationCheck `json:"checks"`
}

// ValidationCheck is one post-migration validation result.
type ValidationCheck struct {
	Scope   string   `json:"scope"`
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Details []string `json:"details"`
}

// RepositoryDataMigrationCommand configures repository-data migration.
type RepositoryDataMigrationCommand struct {
	SourceBaseURL              string     `json:"sourceBaseUrl"`
	SourceUsername             string     `json:"sourceUsername,omitempty"`
	SourcePassword             string     `json:"sourcePassword,omitempty"`
	Username                   string     `json:"username,omitempty"`
	Password                   string     `json:"password,omitempty"`
	SourceNexusVersion         *string    `json:"sourceNexusVersion,omitempty"`
	Repositories               []string   `json:"repositories,omitempty"`
	RepositoryNames            *string    `json:"repositoryNames,omitempty"`
	BackupProxyRepositories    []string   `json:"backupProxyRepositories,omitempty"`
	BackupProxyRepositoryNames *string    `json:"backupProxyRepositoryNames,omitempty"`
	PageSize                   *int       `json:"pageSize,omitempty"`
	Concurrency                *int       `json:"concurrency,omitempty"`
	ChecksumValidation         *bool      `json:"checksumValidation,omitempty"`
	MetadataSince              *time.Time `json:"metadataSince,omitempty"`
}

// RepositoryDataMigrationStatus is a persistent data-migration job snapshot.
type RepositoryDataMigrationStatus struct {
	JobID                   int64                                     `json:"jobId"`
	Status                  string                                    `json:"status"`
	StartedAt               *time.Time                                `json:"startedAt"`
	SourceNexusVersion      *string                                   `json:"sourceNexusVersion"`
	SourceBaseURL           *string                                   `json:"sourceBaseUrl"`
	Repositories            int                                       `json:"repositories"`
	DiscoveredAssets        int64                                     `json:"discoveredAssets"`
	TotalAssets             int64                                     `json:"totalAssets"`
	MigratedAssets          int64                                     `json:"migratedAssets"`
	FailedAssets            int64                                     `json:"failedAssets"`
	PendingAssets           int64                                     `json:"pendingAssets"`
	PackageMigrationEnabled bool                                      `json:"packageMigrationEnabled"`
	Active                  bool                                      `json:"active"`
	FailedRepositories      bool                                      `json:"failedRepositories"`
	SourceAdapter           *string                                   `json:"sourceAdapter"`
	ProfileHash             *string                                   `json:"profileHash"`
	PlanHash                *string                                   `json:"planHash"`
	SourceProfile           *NexusSourceProfile                       `json:"sourceProfile"`
	MigrationPlan           *NexusMigrationPlan                       `json:"migrationPlan"`
	RepositoryJobs          []RepositoryDataMigrationRepositoryStatus `json:"repositoryJobs"`
}

// RepositoryDataMigrationRepositoryStatus contains per-repository job progress.
type RepositoryDataMigrationRepositoryStatus struct {
	ID                   int64   `json:"id"`
	SourceRepositoryName string  `json:"sourceRepositoryName"`
	TargetRepositoryName string  `json:"targetRepositoryName"`
	Format               string  `json:"format"`
	Status               string  `json:"status"`
	CursorPath           *string `json:"cursorPath"`
	TotalAssets          int64   `json:"totalAssets"`
	DiscoveredAssets     int64   `json:"discoveredAssets"`
	MigratedAssets       int64   `json:"migratedAssets"`
	FailedAssets         int64   `json:"failedAssets"`
	PendingAssets        int64   `json:"pendingAssets"`
	LastError            *string `json:"lastError"`
}
