package client

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	"resty.dev/v3"
)

func TestWithInsecureSkipVerifyPreservesTLSSettings(t *testing.T) {
	restyClient := resty.New()
	restyClient.SetBaseURL("https://registry.example")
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

func TestWithInsecureSkipVerifyDoesNotConfigureHTTP(t *testing.T) {
	restyClient := resty.New()
	restyClient.SetBaseURL("http://registry.example")

	options := clientOptions{}
	WithInsecureSkipVerify()(&options)
	for _, configure := range options.restyOptions {
		configure(restyClient)
	}

	if got := restyClient.TLSClientConfig(); got != nil {
		t.Fatalf("HTTP URL TLS config = %+v, want nil", got)
	}
}

func TestNewClientKeepsTLSVerificationEnabledByDefault(t *testing.T) {
	t.Setenv("KKREPO_INSECURE", "true")

	apiClient := NewClient("https://registry.example")
	if got := apiClient.httpClient.TLSClientConfig(); got != nil && got.InsecureSkipVerify {
		t.Fatal("expected TLS verification to remain enabled without the explicit option")
	}
}

func TestClientListsBlobStoresFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []Option{WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, WithInsecureSkipVerify())
	}

	apiClient := NewClient(config.URL, options...)
	var response struct {
		Stores []json.RawMessage `json:"stores"`
	}
	if err := apiClient.Do(
		testenv.Context(t),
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
