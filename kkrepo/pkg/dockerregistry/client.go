package dockerregistry

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/krabt/kkrepo-client/kkrepo/pkg/client"
)

const (
	defaultRegistryPrefix = "v2"
	tokenPath             = "service/rest/v1/docker/token"
)

// Client executes Docker Registry V2 and OCI operations using the shared
// kkRepo client. NewClient expects the shared client's base URL to be the
// registry origin, without a /v2 suffix.
type Client struct {
	client      *client.Client
	imagePrefix string
	catalogPath string
}

// NewClient creates a registry client for a registry origin. Image names are
// routed under /v2/{name}, and registry-level operations use /v2.
func NewClient(c *client.Client) *Client {
	return &Client{
		client:      c,
		imagePrefix: defaultRegistryPrefix,
		catalogPath: defaultRegistryPrefix + "/_catalog",
	}
}

// NewConnectorClient creates a client for the repository-connector layout.
// The shared client's base URL must be the registry origin; the connector
// routes image paths under /v2/{name}.
func NewConnectorClient(c *client.Client) *Client {
	return NewClient(c)
}

// NewRepositoryClient creates a client for the shared-entrypoint layout,
// binding image operations to /v2/{repository}. The repository may itself
// contain safe slash-separated path segments.
func NewRepositoryClient(c *client.Client, repository string) (*Client, error) {
	escaped, err := escapePathSegments(repository)
	if err != nil {
		return nil, fmt.Errorf("invalid repository name: %w", err)
	}
	prefix := defaultRegistryPrefix + "/" + escaped
	return &Client{
		client:      c,
		imagePrefix: prefix,
		catalogPath: prefix + "/_catalog",
	}, nil
}

// CheckVersion checks that the registry API is available.
func (c *Client) CheckVersion(ctx context.Context, headers http.Header) (*OperationResponse, error) {
	return c.operation(ctx, http.MethodGet, defaultRegistryPrefix+"/", headers, nil, http.StatusOK)
}

// HeadVersion checks registry API availability without requesting a body.
func (c *Client) HeadVersion(ctx context.Context, headers http.Header) (*OperationResponse, error) {
	return c.operation(ctx, http.MethodHead, defaultRegistryPrefix+"/", headers, nil, http.StatusOK)
}

// ListCatalog returns a paginated repository catalog.
func (c *Client) ListCatalog(ctx context.Context, params PaginationParams) (*RegistryResponse[Catalog], error) {
	path := withPagination(c.catalogPath, params)
	headers := mergeHeaders(params.Headers, "Accept", "application/json")
	metadata, body, err := jsonRequest[Catalog](c, ctx, http.MethodGet, path, headers, nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	return &RegistryResponse[Catalog]{Metadata: metadata, Value: body}, nil
}

// GetManifest fetches a tag- or digest-addressed manifest. The body is left
// open so callers can stream it; callers must close it.
func (c *Client) GetManifest(ctx context.Context, name, reference string, options ManifestOptions) (*ManifestResponse, error) {
	path, err := c.manifestPath(name, reference)
	if err != nil {
		return nil, err
	}
	headers := mergeHeaders(options.Headers, "Accept", strings.Join(options.Accept, ", "))
	if len(options.Accept) == 0 && headers.Get("Accept") == "" {
		headers.Set("Accept", "*/*")
	}
	resp, metadata, err := c.raw(ctx, http.MethodGet, path, headers, nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	return &ManifestResponse{Metadata: metadata, Body: resp.Body}, nil
}

// HeadManifest checks whether a manifest exists.
func (c *Client) HeadManifest(ctx context.Context, name, reference string, options ManifestOptions) (*OperationResponse, error) {
	path, err := c.manifestPath(name, reference)
	if err != nil {
		return nil, err
	}
	headers := mergeHeaders(options.Headers, "Accept", strings.Join(options.Accept, ", "))
	if len(options.Accept) == 0 && headers.Get("Accept") == "" {
		headers.Set("Accept", "*/*")
	}
	return c.operation(ctx, http.MethodHead, path, headers, nil, http.StatusOK)
}

// PutManifest publishes a manifest using the given registry media type. Tags
// are encoded as repeated tag query parameters.
func (c *Client) PutManifest(ctx context.Context, name, reference string, body io.Reader, options PublishManifestOptions) (*OperationResponse, error) {
	path, err := c.manifestPath(name, reference)
	if err != nil {
		return nil, err
	}
	if options.ContentType == "" {
		return nil, fmt.Errorf("manifest Content-Type is required")
	}
	query := url.Values{}
	for _, tag := range options.Tags {
		query.Add("tag", tag)
	}
	path = withQuery(path, query)
	headers := mergeHeaders(options.Headers, "Content-Type", options.ContentType)
	headers.Set("Content-Type", options.ContentType)
	headers.Set("Accept", "*/*")
	return c.operation(ctx, http.MethodPut, path, headers, body, http.StatusCreated)
}

// DeleteManifest deletes the selected manifest reference.
func (c *Client) DeleteManifest(ctx context.Context, name, reference string, headers http.Header) (*OperationResponse, error) {
	path, err := c.manifestPath(name, reference)
	if err != nil {
		return nil, err
	}
	return c.operation(ctx, http.MethodDelete, path, headers, nil, http.StatusAccepted)
}

// GetBlob streams the blob or requested byte range. The caller must close the
// returned body.
func (c *Client) GetBlob(ctx context.Context, name, digest string, options BlobOptions) (*BlobResponse, error) {
	path, err := c.blobPath(name, digest)
	if err != nil {
		return nil, err
	}
	headers := mergeHeaders(options.Headers, "Accept", MediaTypeOctetStream)
	if options.Range != "" {
		headers.Set("Range", options.Range)
	}
	resp, metadata, err := c.raw(ctx, http.MethodGet, path, headers, nil, http.StatusOK, http.StatusPartialContent)
	if err != nil {
		return nil, err
	}
	return &BlobResponse{Metadata: metadata, Body: resp.Body}, nil
}

// HeadBlob checks whether a blob exists.
func (c *Client) HeadBlob(ctx context.Context, name, digest string, headers http.Header) (*OperationResponse, error) {
	path, err := c.blobPath(name, digest)
	if err != nil {
		return nil, err
	}
	headers = mergeHeaders(headers, "Accept", MediaTypeOctetStream)
	return c.operation(ctx, http.MethodHead, path, headers, nil, http.StatusOK)
}

// DeleteBlob deletes a blob when allowed by repository policy.
func (c *Client) DeleteBlob(ctx context.Context, name, digest string, headers http.Header) (*OperationResponse, error) {
	path, err := c.blobPath(name, digest)
	if err != nil {
		return nil, err
	}
	return c.operation(ctx, http.MethodDelete, path, headers, nil, http.StatusAccepted)
}

// StartBlobUpload creates an upload session or completes a cross-repository
// mount when Mount is supplied.
func (c *Client) StartBlobUpload(ctx context.Context, name string, options BlobUploadStartOptions) (*UploadResponse, error) {
	path, err := c.uploadsPath(name)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	if options.Mount != "" {
		query.Set("mount", options.Mount)
	}
	if options.From != "" {
		query.Set("from", options.From)
	}
	path = withQuery(path, query)
	headers := mergeHeaders(options.Headers, "Accept", "*/*")
	metadata, err := c.operationMeta(ctx, http.MethodPost, path, headers, nil, http.StatusAccepted, http.StatusCreated)
	if err != nil {
		return nil, err
	}
	return &UploadResponse{Metadata: metadata}, nil
}

// GetBlobUploadStatus reads upload-session status.
func (c *Client) GetBlobUploadStatus(ctx context.Context, name, uuid string, headers http.Header) (*UploadResponse, error) {
	path, err := c.uploadPath(name, uuid)
	if err != nil {
		return nil, err
	}
	return c.getBlobUploadStatus(ctx, path, headers, http.MethodGet)
}

// GetBlobUploadStatusAt reads upload-session status using a server-provided
// Location. Absolute locations are reduced to their path and query so requests
// continue to use the configured shared-client origin.
func (c *Client) GetBlobUploadStatusAt(ctx context.Context, location string, headers http.Header) (*UploadResponse, error) {
	path, err := uploadLocationPath(location)
	if err != nil {
		return nil, err
	}
	return c.getBlobUploadStatus(ctx, path, headers, http.MethodGet)
}

func (c *Client) getBlobUploadStatus(ctx context.Context, path string, headers http.Header, method string) (*UploadResponse, error) {
	metadata, err := c.operationMeta(ctx, method, path, headers, nil, http.StatusNoContent)
	if err != nil {
		return nil, err
	}
	return &UploadResponse{Metadata: metadata}, nil
}

// HeadBlobUploadStatus reads upload-session status without requesting a body.
func (c *Client) HeadBlobUploadStatus(ctx context.Context, name, uuid string, headers http.Header) (*UploadResponse, error) {
	path, err := c.uploadPath(name, uuid)
	if err != nil {
		return nil, err
	}
	return c.headBlobUploadStatus(ctx, path, headers)
}

// HeadBlobUploadStatusAt reads upload-session status using a server-provided
// Location while retaining the configured shared-client origin.
func (c *Client) HeadBlobUploadStatusAt(ctx context.Context, location string, headers http.Header) (*UploadResponse, error) {
	path, err := uploadLocationPath(location)
	if err != nil {
		return nil, err
	}
	return c.headBlobUploadStatus(ctx, path, headers)
}

func (c *Client) headBlobUploadStatus(ctx context.Context, path string, headers http.Header) (*UploadResponse, error) {
	metadata, err := c.operationMeta(ctx, http.MethodHead, path, headers, nil, http.StatusNoContent)
	if err != nil {
		return nil, err
	}
	return &UploadResponse{Metadata: metadata}, nil
}

// PatchBlobUpload appends a streamed chunk to an upload session.
func (c *Client) PatchBlobUpload(ctx context.Context, name, uuid string, body io.Reader, options UploadChunkOptions) (*UploadResponse, error) {
	path, err := c.uploadPath(name, uuid)
	if err != nil {
		return nil, err
	}
	return c.patchBlobUpload(ctx, path, body, options)
}

// PatchBlobUploadAt appends a streamed chunk using the server-provided upload
// Location, preserving any query parameters returned with it.
func (c *Client) PatchBlobUploadAt(ctx context.Context, location string, body io.Reader, options UploadChunkOptions) (*UploadResponse, error) {
	path, err := uploadLocationPath(location)
	if err != nil {
		return nil, err
	}
	return c.patchBlobUpload(ctx, path, body, options)
}

func (c *Client) patchBlobUpload(ctx context.Context, path string, body io.Reader, options UploadChunkOptions) (*UploadResponse, error) {
	headers := mergeHeaders(options.Headers, "Content-Type", MediaTypeOctetStream)
	headers.Set("Content-Type", MediaTypeOctetStream)
	headers.Set("Accept", "*/*")
	if options.ContentRange != "" {
		headers.Set("Content-Range", options.ContentRange)
	}
	metadata, err := c.operationMeta(ctx, http.MethodPatch, path, headers, body, http.StatusAccepted)
	if err != nil {
		return nil, err
	}
	return &UploadResponse{Metadata: metadata}, nil
}

// CompleteBlobUpload completes an upload session, optionally sending a final
// streamed body. Digest is required by the Registry API.
func (c *Client) CompleteBlobUpload(ctx context.Context, name, uuid string, options CompleteBlobUploadOptions) (*OperationResponse, error) {
	path, err := c.uploadPath(name, uuid)
	if err != nil {
		return nil, err
	}
	return c.completeBlobUpload(ctx, path, options)
}

// CompleteBlobUploadAt completes an upload using the server-provided upload
// Location, preserving its query parameters.
func (c *Client) CompleteBlobUploadAt(ctx context.Context, location string, options CompleteBlobUploadOptions) (*OperationResponse, error) {
	path, err := uploadLocationPath(location)
	if err != nil {
		return nil, err
	}
	return c.completeBlobUpload(ctx, path, options)
}

func (c *Client) completeBlobUpload(ctx context.Context, path string, options CompleteBlobUploadOptions) (*OperationResponse, error) {
	if options.Digest == "" {
		return nil, fmt.Errorf("upload digest is required")
	}
	query := url.Values{}
	query.Set("digest", options.Digest)
	path = withQuery(path, query)
	headers := mergeHeaders(options.Headers, "Accept", "*/*")
	if options.Body != nil {
		headers.Set("Content-Type", MediaTypeOctetStream)
	}
	if options.ContentRange != "" {
		headers.Set("Content-Range", options.ContentRange)
	}
	return c.operation(ctx, http.MethodPut, path, headers, options.Body, http.StatusCreated)
}

// CancelBlobUpload cancels an upload session.
func (c *Client) CancelBlobUpload(ctx context.Context, name, uuid string, headers http.Header) (*OperationResponse, error) {
	path, err := c.uploadPath(name, uuid)
	if err != nil {
		return nil, err
	}
	return c.cancelBlobUpload(ctx, path, headers)
}

// CancelBlobUploadAt cancels the session at a server-provided upload Location.
func (c *Client) CancelBlobUploadAt(ctx context.Context, location string, headers http.Header) (*OperationResponse, error) {
	path, err := uploadLocationPath(location)
	if err != nil {
		return nil, err
	}
	return c.cancelBlobUpload(ctx, path, headers)
}

func (c *Client) cancelBlobUpload(ctx context.Context, path string, headers http.Header) (*OperationResponse, error) {
	return c.operation(ctx, http.MethodDelete, path, headers, nil, http.StatusNoContent)
}

// ListTags returns a paginated tag list for an image.
func (c *Client) ListTags(ctx context.Context, name string, params PaginationParams) (*RegistryResponse[TagList], error) {
	image, err := c.imagePath(name)
	if err != nil {
		return nil, err
	}
	path := withPagination(image+"/tags/list", params)
	headers := mergeHeaders(params.Headers, "Accept", "application/json")
	metadata, body, err := jsonRequest[TagList](c, ctx, http.MethodGet, path, headers, nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	return &RegistryResponse[TagList]{Metadata: metadata, Value: body}, nil
}

// ListReferrers returns OCI referrers for a subject digest.
func (c *Client) ListReferrers(ctx context.Context, name, digest string, options ReferrersOptions) (*RegistryResponse[Referrers], error) {
	path, err := c.referrersPath(name, digest)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	if options.ArtifactType != "" {
		query.Set("artifactType", options.ArtifactType)
	}
	path = withQuery(path, query)
	headers := mergeHeaders(options.Headers, "Accept", MediaTypeOCIIndex)
	metadata, body, err := jsonRequest[Referrers](c, ctx, http.MethodGet, path, headers, nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	return &RegistryResponse[Referrers]{Metadata: metadata, Value: body}, nil
}

// GetToken exchanges optional Basic credentials and scope values for a bearer
// token. Scope values are sent as repeated query parameters.
func (c *Client) GetToken(ctx context.Context, options TokenOptions) (*RegistryResponse[Token], error) {
	query := url.Values{}
	if options.Service != "" {
		query.Set("service", options.Service)
	}
	for _, scope := range options.Scopes {
		query.Add("scope", scope)
	}
	headers := mergeHeaders(options.Headers, "Accept", "application/json")
	if (options.Username != "" || options.Password != "") && headers.Get("Authorization") == "" {
		credentials := options.Username + ":" + options.Password
		headers.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(credentials)))
	}
	metadata, body, err := jsonRequest[Token](c, ctx, http.MethodGet, withQuery(tokenPath, query), headers, nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	return &RegistryResponse[Token]{Metadata: metadata, Value: body}, nil
}

func (c *Client) manifestPath(name, reference string) (string, error) {
	image, err := c.imagePath(name)
	if err != nil {
		return "", err
	}
	ref, err := escapePathValue(reference)
	if err != nil {
		return "", fmt.Errorf("invalid manifest reference: %w", err)
	}
	return image + "/manifests/" + ref, nil
}

func (c *Client) blobPath(name, digest string) (string, error) {
	image, err := c.imagePath(name)
	if err != nil {
		return "", err
	}
	escapedDigest, err := escapePathValue(digest)
	if err != nil {
		return "", fmt.Errorf("invalid blob digest: %w", err)
	}
	return image + "/blobs/" + escapedDigest, nil
}

func (c *Client) uploadsPath(name string) (string, error) {
	image, err := c.imagePath(name)
	if err != nil {
		return "", err
	}
	return image + "/blobs/uploads/", nil
}

func (c *Client) uploadPath(name, uuid string) (string, error) {
	base, err := c.uploadsPath(name)
	if err != nil {
		return "", err
	}
	escapedUUID, err := escapePathValue(uuid)
	if err != nil {
		return "", fmt.Errorf("invalid upload UUID: %w", err)
	}
	return base + strings.TrimSuffix(escapedUUID, "/"), nil
}

func (c *Client) referrersPath(name, digest string) (string, error) {
	image, err := c.imagePath(name)
	if err != nil {
		return "", err
	}
	escapedDigest, err := escapePathValue(digest)
	if err != nil {
		return "", fmt.Errorf("invalid subject digest: %w", err)
	}
	return image + "/referrers/" + escapedDigest, nil
}

func (c *Client) imagePath(name string) (string, error) {
	escaped, err := escapePathSegments(name)
	if err != nil {
		return "", fmt.Errorf("invalid image name: %w", err)
	}
	return c.imagePrefix + "/" + escaped, nil
}

func (c *Client) operation(ctx context.Context, method, path string, headers http.Header, body io.Reader, codes ...int) (*OperationResponse, error) {
	metadata, err := c.operationMeta(ctx, method, path, headers, body, codes...)
	if err != nil {
		return nil, err
	}
	return &OperationResponse{Metadata: metadata}, nil
}

func (c *Client) operationMeta(ctx context.Context, method, path string, headers http.Header, body io.Reader, codes ...int) (ResponseMetadata, error) {
	resp, metadata, err := c.raw(ctx, method, path, headers, body, codes...)
	if err != nil {
		return ResponseMetadata{}, err
	}
	if resp.Body != nil {
		if _, err := io.Copy(io.Discard, resp.Body); err != nil {
			_ = resp.Body.Close()
			return ResponseMetadata{}, fmt.Errorf("read %s response: %w", method, err)
		}
		if err := resp.Body.Close(); err != nil {
			return ResponseMetadata{}, fmt.Errorf("close %s response: %w", method, err)
		}
	}
	return metadata, nil
}

func jsonRequest[T any](c *Client, ctx context.Context, method, path string, headers http.Header, body io.Reader, codes ...int) (ResponseMetadata, T, error) {
	var result T
	resp, metadata, err := c.raw(ctx, method, path, headers, body, codes...)
	if err != nil {
		return ResponseMetadata{}, result, err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ResponseMetadata{}, result, fmt.Errorf("decode %s response: %w", method, err)
	}
	return metadata, result, nil
}

func (c *Client) raw(ctx context.Context, method, path string, headers http.Header, body io.Reader, codes ...int) (*http.Response, ResponseMetadata, error) {
	resp, err := c.client.DoRaw(ctx, method, path, headers, body, codes...)
	if err != nil {
		return nil, ResponseMetadata{}, err
	}
	if resp.RawResponse == nil {
		return nil, ResponseMetadata{}, fmt.Errorf("%s %s returned no HTTP response", method, path)
	}
	return resp.RawResponse, metadataFromResponse(resp.RawResponse), nil
}

func metadataFromResponse(resp *http.Response) ResponseMetadata {
	headers := resp.Header.Clone()
	length := resp.ContentLength
	if value := headers.Get("Content-Length"); value != "" {
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			length = parsed
		}
	}
	return ResponseMetadata{
		StatusCode:          resp.StatusCode,
		APIVersion:          headers.Get("Docker-Distribution-API-Version"),
		DockerContentDigest: headers.Get("Docker-Content-Digest"),
		ContentType:         headers.Get("Content-Type"),
		ContentLength:       length,
		Location:            headers.Get("Location"),
		Range:               headers.Get("Range"),
		UploadUUID:          headers.Get("Docker-Upload-UUID"),
		Link:                headers.Get("Link"),
		AcceptRanges:        headers.Get("Accept-Ranges"),
		ContentRange:        headers.Get("Content-Range"),
		OCIFiltersApplied:   headers.Get("OCI-Filters-Applied"),
		WWWAuthenticate:     headers.Get("WWW-Authenticate"),
		Header:              headers,
	}
}

func mergeHeaders(headers http.Header, defaultName, defaultValue string) http.Header {
	result := headers.Clone()
	if result == nil {
		result = make(http.Header)
	}
	if defaultValue != "" && result.Get(defaultName) == "" {
		result.Set(defaultName, defaultValue)
	}
	return result
}

func withPagination(path string, params PaginationParams) string {
	query := url.Values{}
	if params.PageSize != nil {
		query.Set("n", strconv.Itoa(*params.PageSize))
	}
	if params.Last != "" {
		query.Set("last", params.Last)
	}
	return withQuery(path, query)
}

func withQuery(path string, query url.Values) string {
	if len(query) == 0 {
		return path
	}
	parsed, err := url.Parse(path)
	if err != nil {
		return path
	}
	existing := parsed.Query()
	for key, values := range query {
		for _, value := range values {
			existing.Add(key, value)
		}
	}
	parsed.RawQuery = existing.Encode()
	return parsed.String()
}

func escapePathSegments(value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("must not be empty")
	}
	segments := strings.Split(value, "/")
	for i, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return "", fmt.Errorf("invalid path segment %q", segment)
		}
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/"), nil
}

func escapePathValue(value string) (string, error) {
	if value == "" || value == "." || value == ".." {
		return "", fmt.Errorf("invalid path value %q", value)
	}
	return url.PathEscape(value), nil
}

func uploadLocationPath(location string) (string, error) {
	parsed, err := url.Parse(location)
	if err != nil {
		return "", fmt.Errorf("invalid upload Location: %w", err)
	}
	if parsed.Opaque != "" {
		return "", fmt.Errorf("invalid upload Location: opaque URLs are not supported")
	}
	path := parsed.EscapedPath()
	if path == "" {
		return "", fmt.Errorf("invalid upload Location: path is required")
	}
	for _, segment := range strings.Split(parsed.Path, "/") {
		if segment == "." || segment == ".." {
			return "", fmt.Errorf("invalid upload Location: path traversal is not allowed")
		}
	}
	if !strings.HasPrefix(parsed.Path, "/v2/") && !strings.HasPrefix(parsed.Path, "v2/") {
		return "", fmt.Errorf("invalid upload Location: expected a /v2/ path")
	}
	return strings.TrimPrefix(path, "/") + rawQuery(parsed.RawQuery), nil
}

func rawQuery(query string) string {
	if query == "" {
		return ""
	}
	return "?" + query
}
