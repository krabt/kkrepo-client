// Package repositories provides a sub-client for repository configuration and operations.
package repositories

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

const repositoriesPath = "internal/repositories"

// APIError describes a non-success response returned by the API.
type APIError = client.APIError

// Client executes repository API operations using the shared kkRepo client.
type Client struct {
	client *client.Client
}

// NewClient creates a repositories sub-client.
func NewClient(c *client.Client) *Client {
	return &Client{client: c}
}

// ListRepositoriesParams contains optional repository-list filters.
type ListRepositoriesParams struct {
	Purpose *string
}

// ListRepositories returns repositories visible to the caller.
func (c *Client) ListRepositories(ctx context.Context, params ListRepositoriesParams) ([]RepositoryView, error) {
	query := url.Values{}
	if params.Purpose != nil {
		query.Set("purpose", *params.Purpose)
	}

	var result []RepositoryView
	if err := c.client.Do(ctx, http.MethodGet, withQuery(repositoriesPath, query), nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateRepository creates a repository.
func (c *Client) CreateRepository(ctx context.Context, request CreateRepositoryRequest) (*RepositoryView, error) {
	var result RepositoryView
	if err := c.client.Do(ctx, http.MethodPost, repositoriesPath, request, &result, http.StatusCreated); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListUploadableRepositories returns hosted repositories available for uploads.
func (c *Client) ListUploadableRepositories(ctx context.Context) ([]RepositoryView, error) {
	var result []RepositoryView
	path := repositoriesPath + "/uploadable"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// ListRepositoryRecipes returns supported repository format/type combinations.
func (c *Client) ListRepositoryRecipes(ctx context.Context) ([]RepositoryRecipe, error) {
	var result []RepositoryRecipe
	path := repositoriesPath + "/recipes"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// GetConanDefaults reads the default Conan manifest limits.
func (c *Client) GetConanDefaults(ctx context.Context) (*ConanSettings, error) {
	var result ConanSettings
	path := repositoriesPath + "/conan/defaults"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetRepositoryUsage reads the repository usage snapshot.
func (c *Client) GetRepositoryUsage(ctx context.Context) (*RepositoryUsageSnapshot, error) {
	var result RepositoryUsageSnapshot
	path := repositoriesPath + "/statistics/usage"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetRepository returns a repository and its configuration.
func (c *Client) GetRepository(ctx context.Context, name string) (*RepositoryView, error) {
	var result RepositoryView
	path := repositoryPath(name)
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateRepository updates a repository's configuration.
func (c *Client) UpdateRepository(ctx context.Context, name string, request UpdateRepositoryRequest) (*RepositoryView, error) {
	var result RepositoryView
	path := repositoryPath(name)
	if err := c.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteRepository deletes a repository.
func (c *Client) DeleteRepository(ctx context.Context, name string) error {
	return c.client.Do(ctx, http.MethodDelete, repositoryPath(name), nil, nil, http.StatusNoContent)
}

// ReplaceRepositoryMembers replaces the member list of a group repository.
func (c *Client) ReplaceRepositoryMembers(ctx context.Context, name string, request MembersRequest) (*RepositoryView, error) {
	var result RepositoryView
	path := repositoryPath(name) + "/members"
	if err := c.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateRepositoryOutboundProxy sets a proxy repository's outbound proxy mode.
func (c *Client) UpdateRepositoryOutboundProxy(ctx context.Context, name string, request RepositoryOutboundProxyCommand) error {
	path := repositoryPath(name) + "/outbound-proxy"
	return c.client.Do(ctx, http.MethodPut, path, request, nil, http.StatusNoContent)
}

// SetRepositoryOutboundProxyModes updates outbound proxy modes for multiple repositories.
func (c *Client) SetRepositoryOutboundProxyModes(ctx context.Context, modes map[string]OutboundProxyMode) error {
	path := repositoriesPath + "/outbound-proxy/batch"
	return c.client.Do(ctx, http.MethodPut, path, modes, nil, http.StatusNoContent)
}

// TestRepositoryOutboundProxy tests outbound proxy connectivity for a repository.
func (c *Client) TestRepositoryOutboundProxy(ctx context.Context, name string, request OutboundProxyTestCommand) (*OutboundProxyProbeResult, error) {
	var result OutboundProxyProbeResult
	path := repositoryPath(name) + "/outbound-proxy/test"
	if err := c.client.Do(ctx, http.MethodPost, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAptRepositoryStatus returns APT publication status.
func (c *Client) GetAptRepositoryStatus(ctx context.Context, name string) (*AptRepositoryStatus, error) {
	var result AptRepositoryStatus
	path := repositoryPath(name) + "/apt/status"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// RebuildAptRepository rebuilds APT metadata, optionally for one distribution.
func (c *Client) RebuildAptRepository(ctx context.Context, name string, request *AptRebuildRequest) error {
	path := repositoryPath(name) + "/apt/rebuild"
	return c.client.Do(ctx, http.MethodPost, path, request, nil, http.StatusNoContent)
}

// RotateAptSigningKey imports or generates an APT signing key.
func (c *Client) RotateAptSigningKey(ctx context.Context, name string, request AptSigningKeyRequest) (*AptKeyStatus, error) {
	var result AptKeyStatus
	path := repositoryPath(name) + "/apt/signing-key"
	if err := c.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetConanRepositoryStatus returns Conan repository counters.
func (c *Client) GetConanRepositoryStatus(ctx context.Context, name string) (*ConanRepositoryStatus, error) {
	var result ConanRepositoryStatus
	path := repositoryPath(name) + "/conan/status"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAlpineRepositoryStatus returns Alpine publication status.
func (c *Client) GetAlpineRepositoryStatus(ctx context.Context, name string) (*AlpineRepositoryStatus, error) {
	var result AlpineRepositoryStatus
	path := repositoryPath(name) + "/alpine/status"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// RebuildAlpineRepository rebuilds Alpine metadata for a namespace.
func (c *Client) RebuildAlpineRepository(ctx context.Context, name string, request AlpineRebuildRequest) error {
	path := repositoryPath(name) + "/alpine/rebuild"
	return c.client.Do(ctx, http.MethodPost, path, request, nil, http.StatusNoContent)
}

// RotateAlpineSigningKey imports or generates an Alpine signing key.
func (c *Client) RotateAlpineSigningKey(ctx context.Context, name string, request AlpineSigningKeyRequest) (*AlpineKeyStatus, error) {
	var result AlpineKeyStatus
	path := repositoryPath(name) + "/alpine/signing-key"
	if err := c.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetAlpinePublicKey downloads the active Alpine public key and its media type.
func (c *Client) GetAlpinePublicKey(ctx context.Context, name string) (*AlpinePublicKeyResponse, error) {
	path := repositoryPath(name) + "/alpine/public-key"
	response, err := c.client.DoRaw(ctx, http.MethodGet, path, http.Header{
		"Accept": {"application/octet-stream"},
	}, nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	if response.RawResponse == nil || response.RawResponse.Body == nil {
		return nil, fmt.Errorf("GET %s returned no response body", path)
	}

	body, readErr := io.ReadAll(response.RawResponse.Body)
	closeErr := response.RawResponse.Body.Close()
	if readErr != nil {
		return nil, fmt.Errorf("read response body from GET %s: %w", path, readErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close response body from GET %s: %w", path, closeErr)
	}

	return &AlpinePublicKeyResponse{
		Body:        body,
		ContentType: response.RawResponse.Header.Get("Content-Type"),
	}, nil
}

// GetRRepositoryStatus returns R repository index status.
func (c *Client) GetRRepositoryStatus(ctx context.Context, name string) (*RRepositoryStatus, error) {
	var result RRepositoryStatus
	path := repositoryPath(name) + "/r/status"
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// RebuildRRepository rebuilds R repository indexes.
func (c *Client) RebuildRRepository(ctx context.Context, name string) error {
	path := repositoryPath(name) + "/r/rebuild"
	return c.client.Do(ctx, http.MethodPost, path, nil, nil, http.StatusNoContent)
}

func repositoryPath(name string) string {
	return fmt.Sprintf("%s/%s", repositoriesPath, url.PathEscape(name))
}

func withQuery(path string, query url.Values) string {
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}
