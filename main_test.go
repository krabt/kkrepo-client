package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRunWithConfigRequiresAllConnectionValues(t *testing.T) {
	tests := []struct {
		name     string
		baseURL  string
		admin    string
		password string
	}{
		{name: "missing URL", admin: "admin", password: "password"},
		{name: "missing admin", baseURL: "https://kkrepo.example.test", password: "password"},
		{name: "missing password", baseURL: "https://kkrepo.example.test", admin: "admin"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runWithConfig(tt.baseURL, tt.admin, tt.password, false, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), "KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD") {
				t.Fatalf("runWithConfig() error = %v, want missing-configuration error", err)
			}
		})
	}
}

func TestRunWithConfiguredServer(t *testing.T) {
	baseURL := os.Getenv("KKREPO_URL")
	admin := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")
	if baseURL == "" && admin == "" && password == "" {
		t.Skip("set KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD to run the read-only API integration test")
	}
	if baseURL == "" || admin == "" || password == "" {
		t.Fatal("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}
	insecure, err := parseInsecureEnv(baseURL, os.Getenv("KKREPO_INSECURE"))
	if err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := runWithConfig(baseURL, admin, password, insecure, &output); err != nil {
		t.Fatalf("run read-only blob-store verification: %v", err)
	}
	if !strings.Contains(output.String(), "Blob Stores API reachable:") {
		t.Fatal("verification output did not contain the API reachability summary")
	}
}

func TestParseInsecureEnv(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		input   string
		want    bool
		wantErr bool
	}{
		{name: "HTTPS defaults to false", baseURL: "https://example.test", input: "", want: false},
		{name: "HTTPS false", baseURL: "https://example.test", input: "false", want: false},
		{name: "HTTPS true", baseURL: "https://example.test", input: "true", want: true},
		{name: "invalid HTTPS value", baseURL: "https://example.test", input: "invalid", wantErr: true},
		{name: "HTTP ignores true", baseURL: "http://example.test", input: "true", want: false},
		{name: "HTTP ignores invalid value", baseURL: "http://example.test", input: "invalid", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseInsecureEnv(tt.baseURL, tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseInsecureEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("parseInsecureEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}
