package security

import (
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestReadSecurityStateFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []sharedclient.Option{sharedclient.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, sharedclient.WithInsecureSkipVerify())
	}

	service := NewClient(sharedclient.NewClient(config.URL, options...))
	ctx := testenv.Context(t)
	if _, err := service.GetSecurityUiContext(ctx); err != nil {
		t.Fatalf("get security UI context: %v", err)
	}
	if _, err := service.GetSecuritySummary(ctx); err != nil {
		t.Fatalf("get security summary: %v", err)
	}
}
