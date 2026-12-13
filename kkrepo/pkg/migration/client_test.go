package migration

import (
	"context"
	"os"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListRepositoryDataMigrationJobsFromConfiguredServer(t *testing.T) {
	baseURL := os.Getenv("KKREPO_URL")
	admin := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")
	if baseURL == "" && admin == "" && password == "" {
		t.Skip("set KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD to run migration API integration tests")
	}
	if baseURL == "" || admin == "" || password == "" {
		t.Fatal("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	apiClient := NewClient(client.NewClient(baseURL, client.WithBasicAuth(admin, password)))
	jobs, err := apiClient.ListRepositoryDataMigrationJobs(context.Background())
	if err != nil {
		t.Fatalf("list repository-data migration jobs: %v", err)
	}
	if jobs == nil {
		t.Fatal("migration jobs response was null")
	}
}
