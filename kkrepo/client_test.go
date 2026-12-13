package kkrepo

import (
	"context"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
)

func TestNewClientAggregatesServices(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.Path != "/prefix/internal/blob-stores" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		return testutil.NewResponse(r, http.StatusOK, `{"stores":[{"id":1,"name":"store"}]}`), nil
	})

	client := NewClient("https://example.test/prefix", WithHTTPClient(httpClient))
	if client.BlobStores == nil ||
		client.Cleanup == nil ||
		client.DockerRegistry == nil ||
		client.NexusMigration == nil ||
		client.Repositories == nil ||
		client.RoutingRules == nil ||
		client.Security == nil ||
		client.SecurityScanning == nil ||
		client.SystemManagement == nil {
		t.Fatal("NewClient did not initialize all API sub-clients")
	}

	response, err := client.BlobStores.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Stores) != 1 || response.Stores[0].Name != "store" {
		t.Fatalf("unexpected response: %+v", response)
	}
}
