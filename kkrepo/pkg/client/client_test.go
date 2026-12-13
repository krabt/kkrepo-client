package client

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"resty.dev/v3"
)

func TestWithInsecureSkipVerifyPreservesTLSSettings(t *testing.T) {
	restyClient := resty.New()
	originalConfig := &tls.Config{ServerName: "registry.example"}
	restyClient.SetTLSClientConfig(originalConfig)

	options := clientOptions{}
	WithInsecureSkipVerify()(&options)
	for _, configure := range options.restyOptions {
		configure(restyClient)
	}

	got := restyClient.TLSClientConfig()
	if got == nil {
		t.Fatal("expected TLS client config")
	}
	if !got.InsecureSkipVerify {
		t.Fatal("expected certificate verification to be disabled")
	}
	if got.ServerName != originalConfig.ServerName {
		t.Fatalf("ServerName = %q, want %q", got.ServerName, originalConfig.ServerName)
	}
	if originalConfig.InsecureSkipVerify {
		t.Fatal("expected original TLS config to remain unchanged")
	}
}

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
