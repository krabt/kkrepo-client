package blobstores

import (
	"context"
	"fmt"
	"net/http"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

const blobStoresPath = "internal/blob-stores"
const usageSnapshotPath = blobStoresPath + "/statistics/usage"

// APIError describes a non-success response returned by the API.
type APIError = client.APIError

// Client provides the blob-store module's API.
type Client struct {
	client *client.Client
}

// NewClient creates the blob-store sub-client using a shared API client.
func NewClient(c *client.Client) *Client {
	return &Client{client: c}
}

// List returns all configured blob stores.
func (s *Client) List(ctx context.Context) (*BlobStoresResponse, error) {
	var result BlobStoresResponse
	if err := s.client.Do(ctx, http.MethodGet, blobStoresPath, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// Create registers a blob store and returns its view.
func (s *Client) Create(ctx context.Context, request CreateBlobStoreRequest) (*BlobStoreView, error) {
	var result BlobStoreView
	if err := s.client.Do(ctx, http.MethodPost, blobStoresPath, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update replaces a blob store's configuration and returns its updated view.
func (s *Client) Update(ctx context.Context, id int64, request UpdateBlobStoreRequest) (*BlobStoreView, error) {
	var result BlobStoreView
	path := fmt.Sprintf("%s/%d", blobStoresPath, id)
	if err := s.client.Do(ctx, http.MethodPut, path, request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete removes a blob store when it is empty and unreferenced.
func (s *Client) Delete(ctx context.Context, id int64) error {
	path := fmt.Sprintf("%s/%d", blobStoresPath, id)
	return s.client.Do(ctx, http.MethodDelete, path, nil, nil, http.StatusNoContent)
}

// Check probes read and write access to the selected backend.
func (s *Client) Check(ctx context.Context, id int64) (*BlobStoreProbeResult, error) {
	var result BlobStoreProbeResult
	path := fmt.Sprintf("%s/%d/check", blobStoresPath, id)
	if err := s.client.Do(ctx, http.MethodPost, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// Usage returns the cached usage snapshot keyed by blob-store ID.
func (s *Client) Usage(ctx context.Context) (*BlobStoreUsageSnapshot, error) {
	var result BlobStoreUsageSnapshot
	if err := s.client.Do(ctx, http.MethodGet, usageSnapshotPath, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}
