package blobstores

import (
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testenv"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListBlobStoresFromConfiguredServer(t *testing.T) {
	config := testenv.Read(t)
	options := []sharedclient.Option{sharedclient.WithBasicAuth(config.Admin, config.Password)}
	if config.Insecure {
		options = append(options, sharedclient.WithInsecureSkipVerify())
	}

	stores, err := NewClient(sharedclient.NewClient(config.URL, options...)).List(testenv.Context(t))
	if err != nil {
		t.Fatalf("list blob stores: %v", err)
	}
	if stores == nil || stores.Stores == nil {
		t.Fatal("blob-store response did not contain a stores array")
	}
}
