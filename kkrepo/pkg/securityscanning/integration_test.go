package securityscanning

import (
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestReadSecurityScanningStateFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []sharedclient.Option{sharedclient.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, sharedclient.WithInsecureSkipVerify())
	}

	service := NewClient(sharedclient.NewClient(config.URL, options...))
	ctx := testenv.Context(t)
	if _, err := service.GetCapability(ctx); err != nil {
		t.Fatalf("get security-scanning capability: %v", err)
	}
	if _, err := service.GetSummary(ctx); err != nil {
		t.Fatalf("get security-scanning summary: %v", err)
	}
}
