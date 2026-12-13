package migration

import (
	"context"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestRepositoryDataMigrationTriggersJobActions(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		switch {
		case request.Method == http.MethodPost && request.URL.Path == "/internal/migration/nexus/repository-data/start":
			return testutil.NewResponse(request, http.StatusOK, `{"jobId":42,"status":"queued"}`), nil
		case request.Method == http.MethodPost && request.URL.Path == "/internal/migration/nexus/repository-data/jobs/42/metadata/start":
			return testutil.NewResponse(request, http.StatusOK, `{"jobId":42,"status":"metadata_running"}`), nil
		case request.Method == http.MethodPost && request.URL.Path == "/internal/migration/nexus/repository-data/jobs/42/packages/retry-failed":
			return testutil.NewResponse(request, http.StatusOK, `{"jobId":42,"status":"retrying"}`), nil
		default:
			t.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
			return testutil.NewResponse(request, http.StatusNotFound, ""), nil
		}
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))
	ctx := context.Background()

	job, err := service.StartRepositoryDataMigration(ctx, RepositoryDataMigrationCommand{})
	if err != nil || job.JobID != 42 {
		t.Fatalf("StartRepositoryDataMigration() = %+v, %v", job, err)
	}
	if _, err := service.StartRepositoryDataMetadataSync(ctx, 42); err != nil {
		t.Fatalf("StartRepositoryDataMetadataSync() error = %v", err)
	}
	if _, err := service.RetryFailedRepositoryDataPackages(ctx, 42); err != nil {
		t.Fatalf("RetryFailedRepositoryDataPackages() error = %v", err)
	}
}
