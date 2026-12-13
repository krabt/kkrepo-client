package blobstores

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestBlobStoreCreateUsesBasicAuthAndPreservesExplicitZeroValues(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/prefix/internal/blob-stores" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		username, password, ok := r.BasicAuth()
		if !ok || username != "admin" || password != "secret" {
			t.Errorf("unexpected Basic Auth credentials")
		}

		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			return testutil.NewResponse(r, http.StatusBadRequest, ""), nil
		}
		if string(body["name"]) != `"store"` || string(body["pathStyleAccess"]) != "false" ||
			string(body["multipartThresholdBytes"]) != "0" {
			t.Errorf("request omitted explicit values: %s", mustJSON(body))
		}
		if _, ok := body["secretKey"]; ok {
			t.Errorf("unexpected secretKey in request")
		}
		return testutil.NewResponse(r, http.StatusOK, `{"name":"store","accessKey":"","secretConfigured":true}`), nil
	})

	apiClient := client.NewClient("https://example.test/prefix",
		client.WithHTTPClient(httpClient),
		client.WithBasicAuth("admin", "secret"),
	)
	service := NewClient(apiClient)
	created, err := service.Create(context.Background(), CreateBlobStoreRequest{
		Name: "store",
		BlobStoreRequestFields: BlobStoreRequestFields{
			PathStyleAccess:         boolPointer(false),
			MultipartThresholdBytes: int64Pointer(0),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "store" || created.AccessKey != "" || !created.SecretConfigured {
		t.Fatalf("unexpected created store: %+v", created)
	}
}

func TestBlobStoreDeleteAndUsage(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(r *http.Request) (*http.Response, error) {
		switch {
		case r.Method == http.MethodDelete && r.URL.Path == "/internal/blob-stores/7":
			return testutil.NewResponse(r, http.StatusNoContent, ""), nil
		case r.Method == http.MethodGet && r.URL.Path == "/internal/blob-stores/statistics/usage":
			return testutil.NewResponse(r, http.StatusOK, `{"usage":{"7":{"blobCount":"9007199254740993","totalBytes":"12","pendingDeletionCount":"0","pendingDeletionBytes":"0"}},"calculatedAt":"2025-01-02T03:04:05Z","maxAgeSeconds":60}`), nil
		default:
			return testutil.NewResponse(r, http.StatusNotFound, ""), nil
		}
	})

	apiClient := client.NewClient("https://example.test", client.WithHTTPClient(httpClient))
	service := NewClient(apiClient)
	if err := service.Delete(context.Background(), 7); err != nil {
		t.Fatalf("delete: %v", err)
	}
	snapshot, err := service.Usage(context.Background())
	if err != nil {
		t.Fatalf("usage: %v", err)
	}
	if got := snapshot.Usage["7"].BlobCount; got != "9007199254740993" {
		t.Fatalf("blobCount = %q, want exact decimal string", got)
	}
}

func TestBlobStoreListUpdateAndCheck(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(r *http.Request) (*http.Response, error) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/internal/blob-stores":
			return testutil.NewResponse(r, http.StatusOK, `{"stores":[{"id":5,"name":"store"}]}`), nil
		case r.Method == http.MethodPut && r.URL.Path == "/internal/blob-stores/5":
			return testutil.NewResponse(r, http.StatusOK, `{"id":5,"name":"store","path":"new-path"}`), nil
		case r.Method == http.MethodPost && r.URL.Path == "/internal/blob-stores/5/check":
			return testutil.NewResponse(r, http.StatusOK, `{"ok":false,"objectKey":null,"message":"probe failed","summary":{"name":"store","endpoint":null,"region":null,"bucket":null,"path":null,"resolvedPath":null,"state":null,"bucketExists":false,"objectCount":0,"totalSize":0,"message":"probe failed"}}`), nil
		default:
			return testutil.NewResponse(r, http.StatusNotFound, ""), nil
		}
	})

	service := NewClient(client.NewClient("https://example.test", client.WithHTTPClient(httpClient)))
	stores, err := service.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(stores.Stores) != 1 || stores.Stores[0].Name != "store" {
		t.Fatalf("unexpected stores response: %+v", stores)
	}

	path := "new-path"
	updated, err := service.Update(context.Background(), 5, UpdateBlobStoreRequest{
		BlobStoreRequestFields: BlobStoreRequestFields{Path: &path},
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.ID == nil || *updated.ID != 5 || updated.Path != path {
		t.Fatalf("unexpected updated store: %+v", updated)
	}

	probe, err := service.Check(context.Background(), 5)
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if probe.OK || probe.Message == nil || *probe.Message != "probe failed" {
		t.Fatalf("unexpected probe result: %+v", probe)
	}
}

func TestBlobStoreAPIError(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(r *http.Request) (*http.Response, error) {
		return testutil.NewResponse(r, http.StatusConflict, `{"message":"store is in use"}`), nil
	})
	service := NewClient(client.NewClient("https://example.test", client.WithHTTPClient(httpClient)))
	err := service.Delete(context.Background(), 3)
	var apiError *APIError
	if !errors.As(err, &apiError) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiError.StatusCode != http.StatusConflict || apiError.Body != `{"message":"store is in use"}` {
		t.Fatalf("unexpected API error: %+v", apiError)
	}
}

func mustJSON(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func boolPointer(value bool) *bool    { return &value }
func int64Pointer(value int64) *int64 { return &value }
