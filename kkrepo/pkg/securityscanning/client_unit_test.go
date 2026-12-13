package securityscanning

import (
	"context"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListFindingsPreservesExplicitFalseFilters(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		query := request.URL.Query()
		if request.Method != http.MethodGet || request.URL.Path != "/"+securityScanningBasePath+"/findings" {
			t.Errorf("request = %s %s, want GET findings", request.Method, request.URL.Path)
		}
		if query.Get("currentOnly") != "false" || query.Get("hideWaived") != "false" {
			t.Errorf("boolean query = %v, want explicit false values", query)
		}
		return testutil.NewResponse(request, http.StatusOK, `{"items":[]}`), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))
	currentOnly, hideWaived := false, false

	page, err := service.ListFindings(context.Background(), ListFindingsParams{
		CurrentOnly: &currentOnly,
		HideWaived:  &hideWaived,
	})
	if err != nil {
		t.Fatalf("ListFindings() error = %v", err)
	}
	if page.Items == nil {
		t.Fatal("ListFindings() did not decode items array")
	}
}

func TestDownloadSBOMReturnsDocumentBytes(t *testing.T) {
	const document = `{"bomFormat":"CycloneDX","specVersion":"1.5"}`
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.Path != "/"+securityScanningBasePath+"/sboms/17" {
			t.Errorf("request = %s %s, want GET SBOM 17", request.Method, request.URL.Path)
		}
		return testutil.NewResponse(request, http.StatusOK, document), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	body, err := service.DownloadSBOM(context.Background(), 17)
	if err != nil {
		t.Fatalf("DownloadSBOM() error = %v", err)
	}
	if string(body) != document {
		t.Fatalf("DownloadSBOM() = %s, want %s", body, document)
	}
}
