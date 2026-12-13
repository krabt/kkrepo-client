package security

import (
	"context"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestCreateSecurityAPIKeyDecodesReturnedToken(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.Path != "/internal/security/api-keys" {
			t.Errorf("request = %s %s, want POST /internal/security/api-keys", request.Method, request.URL.Path)
		}
		return testutil.NewResponse(request, http.StatusOK, `{"apiKey":{"id":12},"token":"unit-test-token"}`), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	created, err := service.CreateSecurityApiKey(context.Background(), ApiKeyCommand{})
	if err != nil {
		t.Fatalf("CreateSecurityApiKey() error = %v", err)
	}
	if created.Token == nil || *created.Token != "unit-test-token" {
		t.Fatalf("CreateSecurityApiKey() token = %v, want returned token", created.Token)
	}
}

func TestNexusDeleteUserEncodesSourceQuery(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodDelete || request.URL.Path != "/service/rest/v1/security/users/test-user" {
			t.Errorf("request = %s %s, want Nexus user delete path", request.Method, request.URL.Path)
		}
		if got := request.URL.Query().Get("source"); got != "LDAP realm" {
			t.Errorf("source = %q, want original source", got)
		}
		return testutil.NewResponse(request, http.StatusNoContent, ""), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	source := "LDAP realm"
	if err := service.NexusDeleteSecurityUser(context.Background(), "test-user", NexusDeleteSecurityUserParams{
		Source: &source,
	}); err != nil {
		t.Fatalf("NexusDeleteSecurityUser() error = %v", err)
	}
}
