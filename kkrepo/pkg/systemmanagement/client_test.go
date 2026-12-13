package systemmanagement

import (
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestReadStatusAndSettingsFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []client.Option{client.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, client.WithInsecureSkipVerify())
	}

	apiClient := NewClient(client.NewClient(config.URL, options...))
	ctx := testenv.Context(t)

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
