package routingrules

import (
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListRoutingRulesFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []client.Option{client.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, client.WithInsecureSkipVerify())
	}

	apiClient := NewClient(client.NewClient(config.URL, options...))
	rules, err := apiClient.List(testenv.Context(t))
	if err != nil {
		t.Fatalf("list routing rules: %v", err)
	}
	if rules == nil {
		t.Fatal("routing-rules response was null")
	}
}
