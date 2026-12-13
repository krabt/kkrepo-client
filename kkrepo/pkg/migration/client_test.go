package migration

import (
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListRepositoryDataMigrationJobsFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []client.Option{client.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, client.WithInsecureSkipVerify())
	}

	apiClient := NewClient(client.NewClient(config.URL, options...))
	jobs, err := apiClient.ListRepositoryDataMigrationJobs(testenv.Context(t))
	if err != nil {
		t.Fatalf("list repository-data migration jobs: %v", err)
	}
	if jobs == nil {
		t.Fatal("migration jobs response was null")
	}
}
