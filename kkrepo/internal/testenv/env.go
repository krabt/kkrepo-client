package testenv

import (
	"context"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Config contains credentials and TLS settings for API integration tests.
type Config struct {
	URL      string
	Admin    string
	Password string
	Insecure bool
}

// Read loads API test configuration, skipping when no service configuration is set.
func Read(t testing.TB) Config {
	t.Helper()
	config := Config{
		URL:      os.Getenv("KKREPO_URL"),
		Admin:    os.Getenv("KKREPO_ADMIN"),
		Password: os.Getenv("KKREPO_PASSWORD"),
	}

	if config.URL == "" && config.Admin == "" && config.Password == "" {
		t.Skip("set KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD to run API integration tests")
	}
	if config.URL == "" || config.Admin == "" || config.Password == "" {
		t.Fatal("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	parsedURL, err := url.Parse(config.URL)
	if err == nil && strings.EqualFold(parsedURL.Scheme, "https") {
		insecure := os.Getenv("KKREPO_INSECURE")
		if insecure != "" {
			value, err := strconv.ParseBool(insecure)
			if err != nil {
				t.Fatalf("KKREPO_INSECURE must be a boolean value: %v", err)
			}
			config.Insecure = value
		}
	}
	return config
}

// Context returns a bounded context for live API integration tests.
func Context(t testing.TB) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	t.Cleanup(cancel)
	return ctx
}
