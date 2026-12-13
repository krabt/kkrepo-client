// Package cleanup provides a sub-client for cleanup policies, runs, and protections.
package cleanup

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

const cleanupBasePath = "internal/cleanup"

// Client executes cleanup API operations using the shared kkRepo client.
type Client struct {
	client *client.Client
}

// NewClient creates a cleanup sub-client.
func NewClient(c *client.Client) *Client {
	return &Client{client: c}
}

// ListPoliciesParams contains optional cleanup policy pagination parameters.
type ListPoliciesParams struct {
	After *int64
	Limit *int
}

// ListRunsParams contains optional cleanup run filters and pagination.
type ListRunsParams struct {
	PolicyID *int64
	Before   *int64
	Limit    *int
}

// ListRunItemsParams contains optional cleanup item pagination parameters.
type ListRunItemsParams struct {
	After *int64
	Limit *int
}

// ListProtectionsParams contains optional cleanup protection filters and pagination.
type ListProtectionsParams struct {
	After      *int64
	Limit      *int
	ActiveOnly *bool
}

// ListCapabilities returns supported cleanup operations by repository format.
func (c *Client) ListCapabilities(ctx context.Context) ([]CleanupFormatCapability, error) {
	var result []CleanupFormatCapability
	if err := c.client.Do(ctx, http.MethodGet, cleanupBasePath+"/capabilities", nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// ListPolicies returns a page of cleanup policies.
func (c *Client) ListPolicies(ctx context.Context, params ListPoliciesParams) (*CleanupPolicyPage, error) {
	query := url.Values{}
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)

	var result CleanupPolicyPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(cleanupBasePath+"/policies", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreatePolicy creates a paused cleanup policy.
func (c *Client) CreatePolicy(ctx context.Context, request CreateCleanupPolicyRequest) (*CleanupPolicyView, error) {
	var result CleanupPolicyView
	if err := c.client.Do(ctx, http.MethodPost, cleanupBasePath+"/policies", request, &result, http.StatusCreated); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPolicy returns a cleanup policy and its configuration.
func (c *Client) GetPolicy(ctx context.Context, policyID int64) (*CleanupPolicyView, error) {
	var result CleanupPolicyView
	path := fmt.Sprintf("%s/policies/%d", cleanupBasePath, policyID)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdatePolicy replaces a cleanup policy configuration.
func (c *Client) UpdatePolicy(ctx context.Context, policyID int64, request UpdateCleanupPolicyRequest) (*CleanupPolicyView, error) {
	var result CleanupPolicyView
	path := fmt.Sprintf("%s/policies/%d", cleanupBasePath, policyID)
	if err := c.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeletePolicy deletes a cleanup policy at the expected revision.
func (c *Client) DeletePolicy(ctx context.Context, policyID, revision int64) error {
	path := fmt.Sprintf("%s/policies/%d", cleanupBasePath, policyID)
	query := url.Values{"revision": {strconv.FormatInt(revision, 10)}}
	return c.client.Do(ctx, http.MethodDelete, withQuery(path, query), nil, nil, http.StatusNoContent)
}

// PreviewSchedule validates a schedule and returns upcoming run times.
func (c *Client) PreviewSchedule(ctx context.Context, request CleanupScheduleCommand) (*CleanupSchedulePreview, error) {
	var result CleanupSchedulePreview
	path := cleanupBasePath + "/schedules/preview"
	if err := c.client.Do(ctx, http.MethodPost, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// StartRun starts a try run or cleanup execution for a policy.
func (c *Client) StartRun(ctx context.Context, policyID int64, request CleanupRunCommand) (*CleanupRunView, error) {
	var result CleanupRunView
	path := fmt.Sprintf("%s/policies/%d/runs", cleanupBasePath, policyID)
	if err := c.client.Do(ctx, http.MethodPost, path, request, &result, http.StatusAccepted); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListRuns returns cleanup runs matching the supplied filters.
func (c *Client) ListRuns(ctx context.Context, params ListRunsParams) (*CleanupRunPage, error) {
	query := url.Values{}
	setInt64(query, "policyId", params.PolicyID)
	setInt64(query, "before", params.Before)
	setInt(query, "limit", params.Limit)

	var result CleanupRunPage
	if err := c.client.Do(ctx, http.MethodGet, withQuery(cleanupBasePath+"/runs", query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetRun returns a run and its repository progress.
func (c *Client) GetRun(ctx context.Context, runID int64) (*CleanupRunView, error) {
	var result CleanupRunView
	path := fmt.Sprintf("%s/runs/%d", cleanupBasePath, runID)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetRunSummary returns the persisted summary for a cleanup run.
func (c *Client) GetRunSummary(ctx context.Context, runID int64) (*CleanupRun, error) {
	var result CleanupRun
	path := fmt.Sprintf("%s/runs/%d/summary", cleanupBasePath, runID)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetRunDetails returns a run with a bounded set of decision items per repository.
func (c *Client) GetRunDetails(ctx context.Context, runID int64, itemsPerRepository *int) (*CleanupRunDetailView, error) {
	query := url.Values{}
	setInt(query, "itemsPerRepository", itemsPerRepository)

	var result CleanupRunDetailView
	path := fmt.Sprintf("%s/runs/%d/details", cleanupBasePath, runID)
	if err := c.client.Do(ctx, http.MethodGet, withQuery(path, query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// CancelRun requests cooperative cancellation of a non-terminal run.
func (c *Client) CancelRun(ctx context.Context, runID int64) (*CleanupRunView, error) {
	var result CleanupRunView
	path := fmt.Sprintf("%s/runs/%d/cancel", cleanupBasePath, runID)
	if err := c.client.Do(ctx, http.MethodPost, path, nil, &result, http.StatusAccepted); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListRunItems returns decision items for a run repository.
func (c *Client) ListRunItems(
	ctx context.Context,
	runID int64,
	runRepositoryID int64,
	params ListRunItemsParams,
) ([]CleanupRunItem, error) {
	query := url.Values{}
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)

	var result []CleanupRunItem
	path := fmt.Sprintf("%s/runs/%d/repositories/%d/items", cleanupBasePath, runID, runRepositoryID)
	if err := c.client.Do(ctx, http.MethodGet, withQuery(path, query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// ListProtections returns durable cleanup protections.
func (c *Client) ListProtections(ctx context.Context, params ListProtectionsParams) ([]CleanupProtectionView, error) {
	query := url.Values{}
	setInt64(query, "after", params.After)
	setInt(query, "limit", params.Limit)
	setBool(query, "activeOnly", params.ActiveOnly)

	var result []CleanupProtectionView
	path := withQuery(cleanupBasePath+"/protections", query)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateProtection creates a durable cleanup protection.
func (c *Client) CreateProtection(ctx context.Context, request CreateCleanupProtectionRequest) (*CleanupProtectionView, error) {
	var result CleanupProtectionView
	if err := c.client.Do(ctx, http.MethodPost, cleanupBasePath+"/protections", request, &result, http.StatusCreated); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetProtection returns a cleanup protection.
func (c *Client) GetProtection(ctx context.Context, protectionID int64) (*CleanupProtectionView, error) {
	var result CleanupProtectionView
	path := fmt.Sprintf("%s/protections/%d", cleanupBasePath, protectionID)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateProtection replaces a cleanup protection using its expected update time.
func (c *Client) UpdateProtection(ctx context.Context, protectionID int64, request UpdateCleanupProtectionRequest) (*CleanupProtectionView, error) {
	var result CleanupProtectionView
	path := fmt.Sprintf("%s/protections/%d", cleanupBasePath, protectionID)
	if err := c.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteProtection deletes a protection at the expected update time.
func (c *Client) DeleteProtection(ctx context.Context, protectionID int64, updatedAt time.Time) error {
	path := fmt.Sprintf("%s/protections/%d", cleanupBasePath, protectionID)
	query := url.Values{"updatedAt": {updatedAt.Format(time.RFC3339Nano)}}
	return c.client.Do(ctx, http.MethodDelete, withQuery(path, query), nil, nil, http.StatusNoContent)
}

func withQuery(path string, query url.Values) string {
	if encoded := query.Encode(); encoded != "" {
		return path + "?" + encoded
	}
	return path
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
