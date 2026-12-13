package dockerregistry

import (
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestCheckRegistryVersionFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []sharedclient.Option{sharedclient.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, sharedclient.WithInsecureSkipVerify())
	}

	registry := NewClient(sharedclient.NewClient(config.URL, options...))
	if _, err := registry.CheckVersion(testenv.Context(t), http.Header{}); err != nil {
		t.Fatalf("check Registry V2 endpoint: %v", err)
	}
}
