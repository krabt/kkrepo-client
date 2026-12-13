package systemmanagement

import (
	"context"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestCheckForVersionUpdateEscapesQuery(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.Path != "/internal/version-update" {
			t.Errorf("request = %s %s, want GET /internal/version-update", request.Method, request.URL.Path)
		}
		if got := request.URL.Query().Get("currentVersion"); got != "1.2.3+build 4" {
			t.Errorf("currentVersion = %q, want original version string", got)
		}
		return testutil.NewResponse(request, http.StatusOK, `{"updateAvailable":false}`), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	result, err := service.CheckForVersionUpdate(context.Background(), "1.2.3+build 4")
	if err != nil {
		t.Fatalf("CheckForVersionUpdate() error = %v", err)
	}
	if result.UpdateAvailable == nil || *result.UpdateAvailable {
		t.Fatalf("UpdateAvailable = true, want false")
	}
}
