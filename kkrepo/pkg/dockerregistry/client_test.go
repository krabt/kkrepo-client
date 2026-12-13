package dockerregistry

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/krabt/kkrepo-client/kkrepo/internal/testutil"
	sharedclient "github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

func TestGetManifestReturnsStreamAndMetadata(t *testing.T) {
	const manifest = `{"schemaVersion":2}`
	body := &closeTrackingBody{Reader: strings.NewReader(manifest)}
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.Path != "/v2/team/app/manifests/latest" {
			t.Errorf("request = %s %s, want manifest GET", request.Method, request.URL.Path)
		}
		if request.Header.Get("Accept") != MediaTypeOCIManifest {
			t.Errorf("Accept = %q, want OCI manifest media type", request.Header.Get("Accept"))
		}
		response := testutil.NewResponse(request, http.StatusOK, "")
		response.Body = body
		response.Header.Set("Content-Type", MediaTypeOCIManifest)
		response.Header.Set("Docker-Distribution-API-Version", "registry/2.0")
		return response, nil
	})
	registry := NewClient(sharedclient.NewClient("https://registry.example", sharedclient.WithHTTPClient(httpClient)))

	result, err := registry.GetManifest(context.Background(), "team/app", "latest", ManifestOptions{
		Accept: []string{MediaTypeOCIManifest},
	})
	if err != nil {
		t.Fatalf("GetManifest() error = %v", err)
	}
	if result.Metadata.APIVersion != "registry/2.0" || result.Metadata.ContentType != MediaTypeOCIManifest {
		t.Fatalf("metadata = %+v, want registry response headers", result.Metadata)
	}
	got, err := io.ReadAll(result.Body)
	if err != nil {
		t.Fatalf("read manifest body: %v", err)
	}
	if string(got) != manifest {
		t.Fatalf("manifest body = %q, want %q", got, manifest)
	}
	if err := result.Body.Close(); err != nil {
		t.Fatalf("close manifest body: %v", err)
	}
	if !body.closed {
		t.Fatal("manifest body was not closed by caller")
	}
}

func TestBlobUploadFlowPreservesServerLocation(t *testing.T) {
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		switch request.Method {
		case http.MethodPost:
			if request.URL.Path != "/v2/team/app/blobs/uploads/" || request.URL.Query().Get("mount") != "sha256:abc" {
				t.Errorf("start upload request = %s?%s", request.URL.Path, request.URL.RawQuery)
			}
			response := testutil.NewResponse(request, http.StatusAccepted, "")
			response.Header.Set("Location", "/v2/team/app/blobs/uploads/uuid?session=active")
			response.Header.Set("Docker-Upload-UUID", "uuid")
			return response, nil
		case http.MethodPatch:
			if request.URL.Path != "/v2/team/app/blobs/uploads/uuid" || request.URL.Query().Get("session") != "active" {
				t.Errorf("patch request lost upload Location: %s?%s", request.URL.Path, request.URL.RawQuery)
			}
			if request.Header.Get("Content-Range") != "0-4" {
				t.Errorf("Content-Range = %q, want 0-4", request.Header.Get("Content-Range"))
			}
			body, err := io.ReadAll(request.Body)
			if err != nil {
				t.Errorf("read patch body: %v", err)
			}
			if string(body) != "chunk" {
				t.Errorf("patch body = %q, want chunk", body)
			}
			return testutil.NewResponse(request, http.StatusAccepted, ""), nil
		case http.MethodPut:
			if request.URL.Path != "/v2/team/app/blobs/uploads/uuid" ||
				request.URL.Query().Get("session") != "active" ||
				request.URL.Query().Get("digest") != "sha256:final" {
				t.Errorf("complete request = %s?%s", request.URL.Path, request.URL.RawQuery)
			}
			return testutil.NewResponse(request, http.StatusCreated, ""), nil
		default:
			t.Errorf("unexpected method %s", request.Method)
			return testutil.NewResponse(request, http.StatusNotFound, ""), nil
		}
	})
	registry := NewClient(sharedclient.NewClient("https://registry.example", sharedclient.WithHTTPClient(httpClient)))
	ctx := context.Background()

	started, err := registry.StartBlobUpload(ctx, "team/app", BlobUploadStartOptions{Mount: "sha256:abc"})
	if err != nil {
		t.Fatalf("StartBlobUpload() error = %v", err)
	}
	if started.Metadata.Location != "/v2/team/app/blobs/uploads/uuid?session=active" ||
		started.Metadata.UploadUUID != "uuid" {
		t.Fatalf("upload metadata = %+v", started.Metadata)
	}
	location := started.Metadata.Location
	if _, err := registry.PatchBlobUploadAt(ctx, location, bytes.NewBufferString("chunk"), UploadChunkOptions{
		ContentRange: "0-4",
	}); err != nil {
		t.Fatalf("PatchBlobUploadAt() error = %v", err)
	}
	if _, err := registry.CompleteBlobUploadAt(ctx, location, CompleteBlobUploadOptions{Digest: "sha256:final"}); err != nil {
		t.Fatalf("CompleteBlobUploadAt() error = %v", err)
	}
}

func TestManifestAndUploadInputsAreValidatedBeforeRequest(t *testing.T) {
	requests := 0
	httpClient := testutil.NewHTTPClient(func(request *http.Request) (*http.Response, error) {
		requests++
		return testutil.NewResponse(request, http.StatusOK, ""), nil
	})
	registry := NewClient(sharedclient.NewClient("https://registry.example", sharedclient.WithHTTPClient(httpClient)))

	if _, err := registry.PutManifest(context.Background(), "team/app", "latest", strings.NewReader("{}"), PublishManifestOptions{}); err == nil {
		t.Fatal("PutManifest() accepted an empty Content-Type")
	}
	if _, err := registry.CompleteBlobUpload(context.Background(), "team/app", "uuid", CompleteBlobUploadOptions{}); err == nil {
		t.Fatal("CompleteBlobUpload() accepted an empty digest")
	}
	if requests != 0 {
		t.Fatalf("made %d requests for invalid inputs, want none", requests)
	}
}

type closeTrackingBody struct {
	io.Reader
	closed bool
}

func (body *closeTrackingBody) Close() error {
	body.closed = true
	return nil
}
