package client

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"
)

func TestClientListsBlobStoresFromConfiguredServer(t *testing.T) {
	baseURL := os.Getenv("KKREPO_URL")
	admin := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")

	if baseURL == "" && admin == "" && password == "" {
		t.Skip("set KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD to run the API integration test")
	}
	if baseURL == "" || admin == "" || password == "" {
		t.Fatal("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	apiClient := NewClient(baseURL, WithBasicAuth(admin, password))
	var response struct {
		Stores []json.RawMessage `json:"stores"`
	}
	if err := apiClient.Do(
		context.Background(),
		http.MethodGet,
		"internal/blob-stores",
		nil,
		&response,
		http.StatusOK,
	); err != nil {
		t.Fatalf("list blob stores from configured server: %v", err)
	}
	if response.Stores == nil {
		t.Fatal("list blob stores response did not contain a stores array")
	}
	t.Logf("successfully fetched %d blob stores", len(response.Stores))
}
