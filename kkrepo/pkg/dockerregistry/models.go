// Package dockerregistry provides a client for Docker Registry V2 and OCI
// Distribution APIs.
package dockerregistry

import (
	"io"
	"net/http"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

const (
	MediaTypeDockerManifest     = "application/vnd.docker.distribution.manifest.v2+json"
	MediaTypeDockerManifestList = "application/vnd.docker.distribution.manifest.list.v2+json"
	MediaTypeOCIManifest        = "application/vnd.oci.image.manifest.v1+json"
	MediaTypeOCIIndex           = "application/vnd.oci.image.index.v1+json"
	MediaTypeOCIArtifact        = "application/vnd.oci.artifact.manifest.v1+json"
	MediaTypeOctetStream        = "application/octet-stream"
)

// APIError describes a non-success response returned by the registry.
type APIError = client.APIError

// ResponseMetadata contains the status and protocol headers returned by a
// registry operation. Header retains all response headers, including headers
// not currently modeled here.
type ResponseMetadata struct {
	StatusCode          int
	APIVersion          string
	DockerContentDigest string
	ContentType         string
	ContentLength       int64
	Location            string
	Range               string
	UploadUUID          string
	Link                string
	AcceptRanges        string
	ContentRange        string
	OCIFiltersApplied   string
	WWWAuthenticate     string
	Header              http.Header
}

// Catalog is a page of repository names.
type Catalog struct {
	Repositories []string `json:"repositories"`
}

// TagList is a page of tags for an image.
type TagList struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

// Descriptor describes a referenced OCI artifact or image.
type Descriptor struct {
	MediaType    string            `json:"mediaType"`
	Digest       string            `json:"digest"`
	Size         int64             `json:"size"`
	ArtifactType string            `json:"artifactType,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
}

// Referrers is an OCI index containing descriptors that refer to a subject.
type Referrers struct {
	SchemaVersion int          `json:"schemaVersion"`
	MediaType     string       `json:"mediaType"`
	Manifests     []Descriptor `json:"manifests"`
}

// Token is a Docker bearer-token response.
type Token struct {
	Token       string `json:"token"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	IssuedAt    string `json:"issued_at"`
}

// PaginationParams contains the optional registry pagination query values.
type PaginationParams struct {
	PageSize *int
	Last     string
	Headers  http.Header
}

// ManifestOptions defines query and header inputs when fetching a manifest.
type ManifestOptions struct {
	Accept  []string
	Headers http.Header
}

// PublishManifestOptions defines inputs when publishing a manifest.
type PublishManifestOptions struct {
	ContentType string
	Tags        []string
	Headers     http.Header
}

// BlobOptions defines optional byte-range and header inputs for blob reads.
type BlobOptions struct {
	Range   string
	Headers http.Header
}

// BlobUploadStartOptions contains cross-repository mount query values.
type BlobUploadStartOptions struct {
	Mount   string
	From    string
	Headers http.Header
}

// UploadChunkOptions contains optional range and header inputs for a chunk.
type UploadChunkOptions struct {
	ContentRange string
	Headers      http.Header
}

// CompleteBlobUploadOptions contains completion query, body, and header inputs.
type CompleteBlobUploadOptions struct {
	Digest       string
	ContentRange string
	Body         io.Reader
	Headers      http.Header
}

// ReferrersOptions contains the optional OCI artifact-type query filter.
type ReferrersOptions struct {
	ArtifactType string
	Headers      http.Header
}

// TokenOptions contains token query values and optional Basic credentials.
type TokenOptions struct {
	Service  string
	Scopes   []string
	Username string
	Password string
	Headers  http.Header
}

// RegistryResponse combines a JSON registry response with its HTTP metadata.
type RegistryResponse[T any] struct {
	Metadata ResponseMetadata
	Value    T
}

// ManifestResponse contains the raw manifest body and response headers. The
// caller must close Body when finished.
type ManifestResponse struct {
	Metadata ResponseMetadata
	Body     io.ReadCloser
}

// BlobResponse contains a streamed blob body and response headers. The caller
// must close Body when finished.
type BlobResponse struct {
	Metadata ResponseMetadata
	Body     io.ReadCloser
}

// UploadResponse contains upload-session status and registry response headers.
type UploadResponse struct {
	Metadata ResponseMetadata
}

// OperationResponse contains status and headers for operations without a body.
type OperationResponse struct {
	Metadata ResponseMetadata
}
