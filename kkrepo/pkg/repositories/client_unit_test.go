package repositories

import (
	"context"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestListRepositoriesEncodesPurposeFilter(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.Path != "/"+repositoriesPath {
			t.Errorf("request = %s %s, want GET %s", request.Method, request.URL.Path, repositoriesPath)
		}
		if got := request.URL.Query().Get("purpose"); got != "hosted and proxy" {
			t.Errorf("purpose = %q, want original filter", got)
		}
		return testutil.NewResponse(request, http.StatusOK, `[{"name":"central"}]`), nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	purpose := "hosted and proxy"
	repositories, err := service.ListRepositories(context.Background(), ListRepositoriesParams{Purpose: &purpose})
	if err != nil {
		t.Fatalf("ListRepositories() error = %v", err)
	}
	if len(repositories) != 1 {
		t.Fatalf("ListRepositories() returned %d items, want 1", len(repositories))
	}
}

func TestGetAlpinePublicKeyReturnsRawBodyAndContentType(t *testing.T) {
	const publicKey = "-----BEGIN PUBLIC KEY-----\nunit-test\n"
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.Path != "/"+repositoriesPath+"/alpine/alpine/public-key" {
			t.Errorf("request = %s %s, want Alpine public-key GET", request.Method, request.URL.Path)
		}
		response := testutil.NewResponse(request, http.StatusOK, publicKey)
		response.Header.Set("Content-Type", "application/pgp-keys")
		return response, nil
	})
	service := NewClient(sharedclient.NewClient("https://example.test", sharedclient.WithHTTPClient(httpClient)))

	result, err := service.GetAlpinePublicKey(context.Background(), "alpine")
	if err != nil {
		t.Fatalf("GetAlpinePublicKey() error = %v", err)
	}
	if string(result.Body) != publicKey || result.ContentType != "application/pgp-keys" {
		t.Fatalf("GetAlpinePublicKey() = %+v, want body and content type", result)
	}
}
