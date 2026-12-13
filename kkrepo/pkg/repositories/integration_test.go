package repositories

import (
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestReadRepositoryDataFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []sharedclient.Option{sharedclient.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, sharedclient.WithInsecureSkipVerify())
	}

	service := NewClient(sharedclient.NewClient(config.URL, options...))
	ctx := testenv.Context(t)
	if _, err := service.ListRepositories(ctx, ListRepositoriesParams{}); err != nil {
		t.Fatalf("list repositories: %v", err)
	}
	if _, err := service.GetRepositoryUsage(ctx); err != nil {
		t.Fatalf("get repository usage: %v", err)
	}
}
