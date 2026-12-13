// Package migration provides a sub-client for Nexus metadata and repository-data migrations.
package migration

import (
	"context"
	"fmt"
	"net/http"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

const migrationBasePath = "internal/migration/nexus"

// Client executes Nexus migration API operations.
type Client struct {
	client *client.Client
}

// NewClient creates a Nexus migration sub-client.
func NewClient(c *client.Client) *Client {
	return &Client{client: c}
}

// Preflight inspects the source Nexus without writing migration data.
func (c *Client) Preflight(ctx context.Context, request NexusMigrationCommand) (*NexusMigrationPreflight, error) {
	var result NexusMigrationPreflight
	if err := c.client.Do(ctx, http.MethodPost, migrationBasePath+"/preflight", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// Run executes Nexus system metadata migration.
func (c *Client) Run(ctx context.Context, request NexusMigrationCommand) (*NexusMigrationResult, error) {
	var result NexusMigrationResult
	if err := c.client.Do(ctx, http.MethodPost, migrationBasePath+"/run", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// StartRepositoryDataMigration creates and starts an asynchronous migration job.
func (c *Client) StartRepositoryDataMigration(ctx context.Context, request RepositoryDataMigrationCommand) (*RepositoryDataMigrationStatus, error) {
	var result RepositoryDataMigrationStatus
	if err := c.client.Do(ctx, http.MethodPost, migrationBasePath+"/repository-data/start", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListRepositoryDataMigrationJobs returns recent migration jobs.
func (c *Client) ListRepositoryDataMigrationJobs(ctx context.Context) ([]RepositoryDataMigrationStatus, error) {
	var result []RepositoryDataMigrationStatus
	path := migrationBasePath + "/repository-data/jobs"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// GetRepositoryDataMigrationJob reads a migration job by ID.
func (c *Client) GetRepositoryDataMigrationJob(ctx context.Context, jobID int64) (*RepositoryDataMigrationStatus, error) {
	var result RepositoryDataMigrationStatus
	path := fmt.Sprintf("%s/repository-data/jobs/%d", migrationBasePath, jobID)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// StartRepositoryDataMetadataSync starts or resumes metadata discovery.
func (c *Client) StartRepositoryDataMetadataSync(ctx context.Context, jobID int64) (*RepositoryDataMigrationStatus, error) {
	return c.triggerJob(ctx, jobID, "metadata/start")
}

// StartRepositoryDataPackageSync enables and starts package/blob migration.
func (c *Client) StartRepositoryDataPackageSync(ctx context.Context, jobID int64) (*RepositoryDataMigrationStatus, error) {
	return c.triggerJob(ctx, jobID, "packages/start")
}

// RetryFailedRepositoryDataPackages retries failed package/blob migrations.
func (c *Client) RetryFailedRepositoryDataPackages(ctx context.Context, jobID int64) (*RepositoryDataMigrationStatus, error) {
	return c.triggerJob(ctx, jobID, "packages/retry-failed")
}

func (c *Client) triggerJob(ctx context.Context, jobID int64, action string) (*RepositoryDataMigrationStatus, error) {
	var result RepositoryDataMigrationStatus
	path := fmt.Sprintf("%s/repository-data/jobs/%d/%s", migrationBasePath, jobID, action)
	if err := c.client.Do(ctx, http.MethodPost, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}
