// Package routingrules provides a sub-client for Nexus-compatible routing rules.
package routingrules

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

const routingRulesPath = "service/rest/v1/routing-rules"

// Client executes routing-rule API operations.
type Client struct {
	client *client.Client
}

// NewClient creates a routing-rules sub-client.
func NewClient(c *client.Client) *Client {
	return &Client{client: c}
}

// List returns all routing rules.
func (c *Client) List(ctx context.Context) ([]RoutingRuleConfiguration, error) {
	var result []RoutingRuleConfiguration
	if err := c.client.Do(ctx, http.MethodGet, routingRulesPath, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// Create creates a routing rule.
func (c *Client) Create(ctx context.Context, rule RoutingRuleConfiguration) error {
	return c.client.Do(ctx, http.MethodPost, routingRulesPath, rule, nil, http.StatusNoContent)
}

// Get returns a routing rule by name.
func (c *Client) Get(ctx context.Context, name string) (*RoutingRuleConfiguration, error) {
	var result RoutingRuleConfiguration
	path := fmt.Sprintf("%s/%s", routingRulesPath, url.PathEscape(name))
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update replaces a routing rule selected by its existing name.
func (c *Client) Update(ctx context.Context, name string, rule RoutingRuleConfiguration) error {
	path := fmt.Sprintf("%s/%s", routingRulesPath, url.PathEscape(name))
	return c.client.Do(ctx, http.MethodPut, path, rule, nil, http.StatusNoContent)
}

// Delete removes a routing rule by name.
func (c *Client) Delete(ctx context.Context, name string) error {
	path := fmt.Sprintf("%s/%s", routingRulesPath, url.PathEscape(name))
	return c.client.Do(ctx, http.MethodDelete, path, nil, nil, http.StatusNoContent)
}

// ListRepositories returns repository names assigned to a routing rule.
func (c *Client) ListRepositories(ctx context.Context, name string) ([]string, error) {
	var result []string
	path := fmt.Sprintf("internal/routing-rules/%s/repositories", url.PathEscape(name))
	if err := c.client.Do(ctx, http.MethodGet, path, nil, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return result, nil
}

// Preview evaluates a routing rule against a repository-relative path.
func (c *Client) Preview(ctx context.Context, request RoutingRulePreview) (*RoutingRulePreviewResult, error) {
	var result RoutingRulePreviewResult
	if err := c.client.Do(ctx, http.MethodPost, "internal/routing-rules/preview", request, &result, http.StatusOK); err != nil {
		return nil, err
	}
	return &result, nil
}
