package systemmanagement

import (
	"context"
	"os"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestReadStatusAndSettingsFromConfiguredServer(t *testing.T) {
	baseURL := os.Getenv("KKREPO_URL")
	admin := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")
	if baseURL == "" && admin == "" && password == "" {
		t.Skip("set KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD to run system API integration tests")
	}
	if baseURL == "" || admin == "" || password == "" {
		t.Fatal("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	apiClient := NewClient(client.NewClient(baseURL, client.WithBasicAuth(admin, password)))
	ctx := context.Background()

	status, err := apiClient.GetInternalStatus(ctx)
	if err != nil {
		t.Fatalf("get internal status: %v", err)
	}
	if status.Service != "kkrepo" || status.Status == "" {
		t.Fatalf("unexpected internal status: %+v", status)
	}

	uiSettings, err := apiClient.GetUISettings(ctx)
	if err != nil {
		t.Fatalf("get UI settings: %v", err)
	}
	if uiSettings.DefaultLanguage == "" || uiSettings.DefaultTheme == "" {
		t.Fatalf("unexpected UI settings: %+v", uiSettings)
	}

	if _, err := apiClient.GetOutboundProxySettings(ctx); err != nil {
		t.Fatalf("get outbound proxy settings: %v", err)
	}
	if _, err := apiClient.GetDownloadOffloadSettings(ctx); err != nil {
		t.Fatalf("get download-offload settings: %v", err)
	}
}
