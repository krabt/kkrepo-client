package routingrules

import (
	"context"
	"os"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListRoutingRulesFromConfiguredServer(t *testing.T) {
	baseURL := os.Getenv("KKREPO_URL")
	admin := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")
	if baseURL == "" && admin == "" && password == "" {
		t.Skip("set KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD to run routing-rules API integration tests")
	}
	if baseURL == "" || admin == "" || password == "" {
		t.Fatal("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	apiClient := NewClient(client.NewClient(baseURL, client.WithBasicAuth(admin, password)))
	rules, err := apiClient.List(context.Background())
	if err != nil {
		t.Fatalf("list routing rules: %v", err)
	}
	if rules == nil {
		t.Fatal("routing-rules response was null")
	}
}
