package cleanup

import (
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListCapabilitiesFromConfiguredServer(t *testing.T) {
	apiClient := configuredClient(t)
	capabilities, err := NewClient(apiClient).ListCapabilities(testenv.Context(t))
	if err != nil {
		t.Fatalf("list cleanup capabilities: %v", err)
	}
	if capabilities == nil {
		t.Fatal("cleanup capabilities response was null")
	}
}

func TestListPoliciesFromConfiguredServer(t *testing.T) {
	apiClient := configuredClient(t)
	page, err := NewClient(apiClient).ListPolicies(testenv.Context(t), ListPoliciesParams{})
	if err != nil {
		t.Fatalf("list cleanup policies: %v", err)
	}
	if page == nil || page.Items == nil {
		t.Fatal("cleanup policy response did not contain an items array")
	}
}

func configuredClient(t *testing.T) *client.Client {
	t.Helper()
	config := testenv.Read(t)
	options := []client.Option{client.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, client.WithInsecureSkipVerify())
	}
	return client.NewClient(config.URL, options...)
}
