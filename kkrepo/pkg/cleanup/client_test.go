package cleanup

import (
	"context"
	"os"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListCapabilitiesFromConfiguredServer(t *testing.T) {
	apiClient := configuredClient(t)
	capabilities, err := NewClient(apiClient).ListCapabilities(context.Background())
	if err != nil {
		t.Fatalf("list cleanup capabilities: %v", err)
	}
	if capabilities == nil {
		t.Fatal("cleanup capabilities response was null")
	}
}

func TestListPoliciesFromConfiguredServer(t *testing.T) {
	apiClient := configuredClient(t)
	page, err := NewClient(apiClient).ListPolicies(context.Background(), ListPoliciesParams{})
	if err != nil {
		t.Fatalf("list cleanup policies: %v", err)
	}
	if page == nil || page.Items == nil {
		t.Fatal("cleanup policy response did not contain an items array")
	}
}

func configuredClient(t *testing.T) *client.Client {
	t.Helper()
	baseURL := os.Getenv("KKREPO_URL")
	admin := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")
	if baseURL == "" && admin == "" && password == "" {
		t.Skip("set KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD to run cleanup API integration tests")
	}
	if baseURL == "" || admin == "" || password == "" {
		t.Fatal("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}
	return client.NewClient(baseURL, client.WithBasicAuth(admin, password))
}
