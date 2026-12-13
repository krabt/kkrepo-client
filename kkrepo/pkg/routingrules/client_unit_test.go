package routingrules

import (
	"context"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestPreviewUsesExtensionEndpointAndDecodesResult(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.Path != "/internal/routing-rules/preview" {
			t.Errorf("request = %s %s, want POST /internal/routing-rules/preview", request.Method, request.URL.Path)
		}
		return testutil.NewResponse(request, http.StatusOK, `{"allowed":true}`), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	result, err := service.Preview(context.Background(), RoutingRulePreview{})
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}
	if !result.Allowed {
		t.Fatalf("Preview() = %+v, want allowed=true", result)
	}
}
