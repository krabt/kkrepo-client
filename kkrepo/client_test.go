package kkrepo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClientAggregatesServices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/internal/blob-stores" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"stores":[{"id":1,"name":"store"}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL)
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
