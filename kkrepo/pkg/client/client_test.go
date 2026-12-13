package client

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	"resty.dev/v3"
)

type testRoundTripper func(*http.Request) (*http.Response, error)

func (f testRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type warningRecorder struct {
	messages []string
}

func (l *warningRecorder) Errorf(string, ...any) {}
func (l *warningRecorder) Debugf(string, ...any) {}
func (l *warningRecorder) Warnf(format string, args ...any) {
	l.messages = append(l.messages, fmt.Sprintf(format, args...))
}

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

func TestNewClientAllowsBasicAuthOverHTTPWithoutWarning(t *testing.T) {
	logger := &warningRecorder{}
	httpClient := &http.Client{
		Transport: testRoundTripper(func(request *http.Request) (*http.Response, error) {
			if request.URL.Scheme != "http" {
				t.Fatalf("request scheme = %q, want http", request.URL.Scheme)
			}
			if username, password, ok := request.BasicAuth(); !ok || username != "admin" || password != "password" {
				t.Fatalf("request BasicAuth() = (%q, %q, %v), want configured credentials", username, password, ok)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"stores":[]}`)),
				Request:    request,
			}, nil
		}),
	}
	apiClient := NewClient(
		"http://registry.example",
		WithBasicAuth("admin", "password"),
		WithHTTPClient(httpClient),
		WithRestyOption(func(client *resty.Client) {
			client.SetLogger(logger)
		}),
	)
	var result struct {
		Stores []json.RawMessage `json:"stores"`
	}
	if err := apiClient.Do(
		t.Context(),
		http.MethodGet,
		"internal/blob-stores",
		nil,
		&result,
		http.StatusOK,
	); err != nil {
		t.Fatalf("HTTP request with BasicAuth failed: %v", err)
	}
	if len(logger.messages) != 0 {
		t.Fatalf("HTTP BasicAuth emitted warnings: %v", logger.messages)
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
