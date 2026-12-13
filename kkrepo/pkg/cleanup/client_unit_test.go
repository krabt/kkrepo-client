package cleanup

import (
	"context"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestDeletePolicyUsesExpectedRevision(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", request.Method)
		}
		if request.URL.Path != "/internal/cleanup/policies/23" {
			t.Errorf("path = %s, want /internal/cleanup/policies/23", request.URL.Path)
		}
		if got := request.URL.Query().Get("revision"); got != "8" {
			t.Errorf("revision = %q, want 8", got)
		}
		return testutil.NewResponse(request, http.StatusNoContent, ""), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	if err := service.DeletePolicy(context.Background(), 23, 8); err != nil {
		t.Fatalf("DeletePolicy() error = %v", err)
	}
}

func TestStartRunAcceptsAsyncResponse(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.Path != "/internal/cleanup/policies/23/runs" {
			t.Errorf("request = %s %s, want POST /internal/cleanup/policies/23/runs", request.Method, request.URL.Path)
		}
		return testutil.NewResponse(request, http.StatusAccepted, `{"run":{"id":91,"state":"queued"}}`), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	run, err := service.StartRun(context.Background(), 23, CleanupRunCommand{})
	if err != nil {
		t.Fatalf("StartRun() error = %v", err)
	}
	if run.Run.ID != 91 || run.Run.State != "queued" {
		t.Fatalf("StartRun() = %+v, want queued run 91", run)
	}
}
