// Package securityscanning provides a sub-client for security scanning APIs.
package securityscanning

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

const securityScanningBasePath = "internal/security/scanning"

// Client executes security-scanning API operations using the shared kkRepo client.
type Client struct {
	client *client.Client
}

// NewClient creates a security-scanning sub-client.
func NewClient(c *client.Client) *Client {
	return &Client{client: c}
}

// ListRepositoriesParams contains optional repository search and pagination parameters.
type ListRepositoriesParams struct {
	Query *string
	After *int64
	Limit *int
}

// ListTasksParams contains task filters, sorting, and pagination parameters.
type ListTasksParams struct {
	RepositoryID *int64
	Status       *TaskStatus
	Query        *string
	After        *int64
	Limit        *int
	Sort         *string
	Direction    *string
	Cursor       *string
}

// ListRunsParams contains scan-run filters, sorting, and pagination parameters.
type ListRunsParams struct {
	RepositoryID *int64
	Query        *string
	After        *int64
	Limit        *int
	Sort         *string
	Direction    *string
	Cursor       *string
}

// ListFindingsParams contains finding filters and pagination parameters.
type ListFindingsParams struct {
	RepositoryID      *int64
	RunID             *int64
	Severity          *Severity
	Query             *string
	After             *int64
	Limit             *int
	CurrentOnly       *bool
	HideWaived        *bool
	PackageName       *string
	InstalledVersion  *string
	ArtifactFormat    *string
	ArtifactNamespace *string
	ArtifactName      *string
	ArtifactVersion   *string
}

// ListFindingGroupsParams contains group filters and cursor pagination.
type ListFindingGroupsParams struct {
	GroupBy           FindingGroupBy
	RepositoryID      *int64
	Severity          *Severity
	Query             *string
	Cursor            *string
	Limit             *int
	CurrentOnly       *bool
	HideWaived        *bool
	PackageName       *string
	InstalledVersion  *string
	ArtifactFormat    *string
	ArtifactNamespace *string
	ArtifactName      *string
	ArtifactVersion   *string
}

// ListFindingArtifactsParams contains cursor and current-result filters.
type ListFindingArtifactsParams struct {
	AfterRepositoryID *int64
	AfterAssetID      *int64
	Limit             *int
	CurrentOnly       *bool
}

// ListPolicyParams contains optional search and pagination parameters.
type ListPolicyParams struct {
	Query *string
	After *int64
	Limit *int
}

// ListPolicyOptionsParams contains policy-option pagination parameters.
type ListPolicyOptionsParams struct {
	AssignedPolicyID *int64
	After            *int64
	Limit            *int
}

// ListWaiversParams contains optional waiver search and pagination parameters.
type ListWaiversParams struct {
	RepositoryID *int64
	Query        *string
	After        *int64
	Limit        *int
}

// PackageWaiverContextParams describes the package whose waiver scope is previewed.
type PackageWaiverContextParams struct {
	PackageName      string
	InstalledVersion *string
	RepositoryID     *int64
	AllRepositories  *bool
}

// GetCapability reports whether security scanning is enabled for the deployment.
func (c *Client) GetCapability(ctx context.Context) (*SecurityScanningCapability, error) {
	var result SecurityScanningCapability
	if err := c.client.Do(ctx, http.MethodGet, securityScanningBasePath+"/capability", nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetSummary returns scanner state and the caller-visible repository summary.
func (c *Client) GetSummary(ctx context.Context) (*Overview, error) {
	var result Overview
	if err := c.client.Do(ctx, http.MethodGet, securityScanningBasePath+"/summary", nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListRepositories returns a page of repositories and their scanning status.
func (c *Client) ListRepositories(ctx context.Context, params ListRepositoriesParams) (*RepositoryPage, error) {
	query := url.Values{}
	setString(query, "q", params.Query)
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)
	var result RepositoryPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/repositories", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListTasks returns scan tasks matching the supplied filters.
func (c *Client) ListTasks(ctx context.Context, params ListTasksParams) (*TaskPage, error) {
	query := url.Values{}
	setInt64(query, "repositoryId", params.RepositoryID)
	setTaskStatus(query, "status", params.Status)
	setString(query, "q", params.Query)
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)
	setString(query, "sort", params.Sort)
	setString(query, "direction", params.Direction)
	setString(query, "cursor", params.Cursor)
	var result TaskPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/tasks", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListRuns returns scan runs matching the supplied filters.
func (c *Client) ListRuns(ctx context.Context, params ListRunsParams) (*RunPage, error) {
	query := url.Values{}
	setInt64(query, "repositoryId", params.RepositoryID)
	setString(query, "q", params.Query)
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)
	setString(query, "sort", params.Sort)
	setString(query, "direction", params.Direction)
	setString(query, "cursor", params.Cursor)
	var result RunPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/runs", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListFindings returns vulnerability findings matching the supplied filters.
func (c *Client) ListFindings(ctx context.Context, params ListFindingsParams) (*FindingPage, error) {
	query := url.Values{}
	setInt64(query, "repositoryId", params.RepositoryID)
	setInt64(query, "runId", params.RunID)
	setSeverity(query, "severity", params.Severity)
	setString(query, "q", params.Query)
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)
	setBool(query, "currentOnly", params.CurrentOnly)
	setBool(query, "hideWaived", params.HideWaived)
	setString(query, "packageName", params.PackageName)
	setString(query, "installedVersion", params.InstalledVersion)
	setString(query, "artifactFormat", params.ArtifactFormat)
	setString(query, "artifactNamespace", params.ArtifactNamespace)
	setString(query, "artifactName", params.ArtifactName)
	setString(query, "artifactVersion", params.ArtifactVersion)
	var result FindingPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/findings", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListFindingGroups returns findings grouped by package or artifact.
func (c *Client) ListFindingGroups(ctx context.Context, params ListFindingGroupsParams) (*FindingGroupPage, error) {
	query := url.Values{"groupBy": {string(params.GroupBy)}}
	setInt64(query, "repositoryId", params.RepositoryID)
	setSeverity(query, "severity", params.Severity)
	setString(query, "q", params.Query)
	setString(query, "cursor", params.Cursor)
	setInt(query, "limit", params.Limit)
	setBool(query, "currentOnly", params.CurrentOnly)
	setBool(query, "hideWaived", params.HideWaived)
	setString(query, "packageName", params.PackageName)
	setString(query, "installedVersion", params.InstalledVersion)
	setString(query, "artifactFormat", params.ArtifactFormat)
	setString(query, "artifactNamespace", params.ArtifactNamespace)
	setString(query, "artifactName", params.ArtifactName)
	setString(query, "artifactVersion", params.ArtifactVersion)
	var result FindingGroupPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/findings/groups", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListFindingArtifacts returns artifacts associated with a finding.
func (c *Client) ListFindingArtifacts(ctx context.Context, findingID int64, params ListFindingArtifactsParams) (*FindingArtifactPage, error) {
	query := url.Values{}
	setInt64(query, "afterRepositoryId", params.AfterRepositoryID)
	setInt64(query, "afterAssetId", params.AfterAssetID)
	setInt(query, "limit", params.Limit)
	setBool(query, "currentOnly", params.CurrentOnly)
	var result FindingArtifactPage
	path := fmt.Sprintf("%s/findings/%d/artifacts", securityScanningBasePath, findingID)
	if err := c.client.Do(ctx, http.MethodGet, withQuery(path, query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetFindingWaiverContext returns waiver targets affected by a finding.
func (c *Client) GetFindingWaiverContext(ctx context.Context, findingID int64, currentOnly *bool) (*FindingWaiverContext, error) {
	query := url.Values{}
	setBool(query, "currentOnly", currentOnly)
	var result FindingWaiverContext
	path := fmt.Sprintf("%s/findings/%d/waiver-context", securityScanningBasePath, findingID)
	if err := c.client.Do(ctx, http.MethodGet, withQuery(path, query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListFindingWaivers returns waiver details associated with a finding.
func (c *Client) ListFindingWaivers(ctx context.Context, findingID int64, currentOnly *bool) (*FindingWaiverDetail, error) {
	query := url.Values{}
	setBool(query, "currentOnly", currentOnly)
	var result FindingWaiverDetail
	path := fmt.Sprintf("%s/findings/%d/waivers", securityScanningBasePath, findingID)
	if err := c.client.Do(ctx, http.MethodGet, withQuery(path, query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAsset returns an asset and its security-scanning state.
func (c *Client) GetAsset(ctx context.Context, assetID int64) (*AssetDetail, error) {
	var result AssetDetail
	path := fmt.Sprintf("%s/assets/%d", securityScanningBasePath, assetID)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// RescanAsset queues a scan for an asset.
func (c *Client) RescanAsset(ctx context.Context, assetID int64) (*RescanResult, error) {
	var result RescanResult
	path := fmt.Sprintf("%s/assets/%d/rescan", securityScanningBasePath, assetID)
	if err := c.client.Do(ctx, http.MethodPost, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// RetryTask queues a failed or cancelled task for retry.
func (c *Client) RetryTask(ctx context.Context, taskID int64) (*TaskMutationResult, error) {
	var result TaskMutationResult
	path := fmt.Sprintf("%s/tasks/%d/retry", securityScanningBasePath, taskID)
	if err := c.client.Do(ctx, http.MethodPost, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// CancelTask cancels a non-terminal scan task.
func (c *Client) CancelTask(ctx context.Context, taskID int64) (*TaskMutationResult, error) {
	var result TaskMutationResult
	path := fmt.Sprintf("%s/tasks/%d/cancel", securityScanningBasePath, taskID)
	if err := c.client.Do(ctx, http.MethodPost, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetRepositoryConfig returns the repository's existing or default scan configuration.
func (c *Client) GetRepositoryConfig(ctx context.Context, repositoryID int64) (*RepositoryScanConfig, error) {
	var result RepositoryScanConfig
	path := fmt.Sprintf("%s/repositories/%d/config", securityScanningBasePath, repositoryID)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateRepositoryConfig saves repository scanning configuration.
func (c *Client) UpdateRepositoryConfig(ctx context.Context, repositoryID int64, request RepositoryScanConfigCommand) (*RepositoryScanConfig, error) {
	var result RepositoryScanConfig
	path := fmt.Sprintf("%s/repositories/%d/config", securityScanningBasePath, repositoryID)
	if err := c.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListPolicies returns scan policy revisions.
func (c *Client) ListPolicies(ctx context.Context, params ListPolicyParams) (*PolicyPage, error) {
	query := url.Values{}
	setString(query, "q", params.Query)
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)
	var result PolicyPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/policies", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreatePolicy creates the first revision of a scan policy.
func (c *Client) CreatePolicy(ctx context.Context, request CreatePolicyCommand) (*ScanPolicy, error) {
	var result ScanPolicy
	if err := c.client.Do(ctx, http.MethodPost, securityScanningBasePath+"/policies", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListPolicyOptions returns policies available for repository configuration.
func (c *Client) ListPolicyOptions(ctx context.Context, params ListPolicyOptionsParams) (*ScanPolicyPage, error) {
	query := url.Values{}
	setInt64(query, "assignedPolicyId", params.AssignedPolicyID)
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)
	var result ScanPolicyPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/policies/options", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// RevisePolicy creates a new immutable policy revision.
func (c *Client) RevisePolicy(ctx context.Context, policyID int64, request PolicyCommand) (*ScanPolicy, error) {
	var result ScanPolicy
	path := fmt.Sprintf("%s/policies/%d", securityScanningBasePath, policyID)
	if err := c.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeletePolicy deletes all revisions of an unused policy.
func (c *Client) DeletePolicy(ctx context.Context, policyID int64) error {
	path := fmt.Sprintf("%s/policies/%d", securityScanningBasePath, policyID)
	return c.client.Do(ctx, http.MethodDelete, path, nil, nil, http.StatusNoContent)
}

// ListWaivers returns waivers visible to the caller.
func (c *Client) ListWaivers(ctx context.Context, params ListWaiversParams) (*WaiverPage, error) {
	query := url.Values{}
	setInt64(query, "repositoryId", params.RepositoryID)
	setString(query, "q", params.Query)
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)
	var result WaiverPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/waivers", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateWaiver creates a finding, asset, repository, or global waiver.
func (c *Client) CreateWaiver(ctx context.Context, request WaiverCommand) (*ScanWaiver, error) {
	var result ScanWaiver
	if err := c.client.Do(ctx, http.MethodPost, securityScanningBasePath+"/waivers", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPackageWaiverContext previews the package waiver scope.
func (c *Client) GetPackageWaiverContext(ctx context.Context, params PackageWaiverContextParams) (*PackageWaiverContext, error) {
	query := url.Values{"packageName": {params.PackageName}}
	setString(query, "installedVersion", params.InstalledVersion)
	setInt64(query, "repositoryId", params.RepositoryID)
	setBool(query, "allRepositories", params.AllRepositories)
	var result PackageWaiverContext
	if err := c.client.Do(ctx, http.MethodGet, withQuery(securityScanningBasePath+"/waivers/package-context", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreatePackageWaiver creates waivers for a package version and replaces confirmed waivers.
func (c *Client) CreatePackageWaiver(ctx context.Context, request PackageWaiverCommand) (*PackageWaiverResult, error) {
	var result PackageWaiverResult
	if err := c.client.Do(ctx, http.MethodPost, securityScanningBasePath+"/waivers/package", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteWaiver deletes a waiver.
func (c *Client) DeleteWaiver(ctx context.Context, waiverID int64) error {
	path := fmt.Sprintf("%s/waivers/%d", securityScanningBasePath, waiverID)
	return c.client.Do(ctx, http.MethodDelete, path, nil, nil, http.StatusNoContent)
}

// DownloadSBOM downloads a CycloneDX JSON document.
func (c *Client) DownloadSBOM(ctx context.Context, sbomID int64) ([]byte, error) {
	var result sbomDocument
	path := fmt.Sprintf("%s/sboms/%d", securityScanningBasePath, sbomID)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return []byte(result), nil
}

func withQuery(path string, query url.Values) string {
	if encoded := query.Encode(); encoded != "" {
		return path + "?" + encoded
	}
	return path
}

func setString(query url.Values, key string, value *string) {
	if value != nil {
		query.Set(key, *value)
	}
}

func setInt64(query url.Values, key string, value *int64) {
	if value != nil {
		query.Set(key, strconv.FormatInt(*value, 10))
	}
}

func setInt(query url.Values, key string, value *int) {
	if value != nil {
		query.Set(key, strconv.Itoa(*value))
	}
}

func setBool(query url.Values, key string, value *bool) {
	if value != nil {
		query.Set(key, strconv.FormatBool(*value))
	}
}

func setTaskStatus(query url.Values, key string, value *TaskStatus) {
	if value != nil {
		query.Set(key, string(*value))
	}
}

func setSeverity(query url.Values, key string, value *Severity) {
	if value != nil {
		query.Set(key, string(*value))
	}
}
