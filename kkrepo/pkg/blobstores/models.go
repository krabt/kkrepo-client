package blobstores

import "time"

// CreateBlobStoreRequest configures a blob store to create.
type CreateBlobStoreRequest struct {
	BlobStoreRequestFields
	Name string `json:"name"`
}

// UpdateBlobStoreRequest configures an existing blob store.
type UpdateBlobStoreRequest struct {
	BlobStoreRequestFields
	Name *string `json:"name,omitempty"`
}

// BlobStoreRequestFields contains backend configuration shared by create and
// update requests. Pointer fields preserve the distinction between omitted
// values and explicitly supplied zero values.
type BlobStoreRequestFields struct {
	Type                    *string `json:"type,omitempty"`
	Engine                  *string `json:"engine,omitempty"`
	Endpoint                *string `json:"endpoint,omitempty"`
	Region                  *string `json:"region,omitempty"`
	Bucket                  *string `json:"bucket,omitempty"`
	Container               *string `json:"container,omitempty"`
	Prefix                  *string `json:"prefix,omitempty"`
	Path                    *string `json:"path,omitempty"`
	AccessKey               *string `json:"accessKey,omitempty"`
	SecretKey               *string `json:"secretKey,omitempty"`
	CredentialSource        *string `json:"credentialSource,omitempty"`
	PathStyleAccess         *bool   `json:"pathStyleAccess,omitempty"`
	MultipartThresholdBytes *int64  `json:"multipartThresholdBytes,omitempty"`
	MultipartPartSizeBytes  *int64  `json:"multipartPartSizeBytes,omitempty"`
	MultipartConcurrency    *int    `json:"multipartConcurrency,omitempty"`
	AccountName             *string `json:"accountName,omitempty"`
	CredentialType          *string `json:"credentialType,omitempty"`
	AccountKey              *string `json:"accountKey,omitempty"`
	SASToken                *string `json:"sasToken,omitempty"`
	ClientID                *string `json:"clientId,omitempty"`
	TenantID                *string `json:"tenantId,omitempty"`
	TokenFilePath           *string `json:"tokenFilePath,omitempty"`
	AuthorityHost           *string `json:"authorityHost,omitempty"`
}

// BlobStoresResponse is the response returned by the list operation.
type BlobStoresResponse struct {
	Stores []BlobStoreView `json:"stores"`
}

// BlobStoreView is a blob store's public configuration and status.
type BlobStoreView struct {
	ID                      *int64  `json:"id"`
	Name                    string  `json:"name"`
	Type                    string  `json:"type"`
	Engine                  string  `json:"engine"`
	State                   string  `json:"state"`
	Endpoint                *string `json:"endpoint"`
	Region                  *string `json:"region"`
	Bucket                  *string `json:"bucket"`
	Prefix                  *string `json:"prefix"`
	Path                    string  `json:"path"`
	ResolvedPath            string  `json:"resolvedPath"`
	PathStyleAccess         bool    `json:"pathStyleAccess"`
	MultipartThresholdBytes int64   `json:"multipartThresholdBytes"`
	MultipartPartSizeBytes  int64   `json:"multipartPartSizeBytes"`
	MultipartConcurrency    int     `json:"multipartConcurrency"`
	Configured              bool    `json:"configured"`
	Source                  string  `json:"source"`
	BucketExists            bool    `json:"bucketExists"`
	ObjectCount             int64   `json:"objectCount"`
	TotalSize               int64   `json:"totalSize"`
	AccessKey               string  `json:"accessKey"`
	AccessKeyConfigured     bool    `json:"accessKeyConfigured"`
	SecretConfigured        bool    `json:"secretConfigured"`
	Message                 string  `json:"message"`
	CredentialSource        string  `json:"credentialSource"`
	AccountName             string  `json:"accountName"`
	ClientID                string  `json:"clientId"`
	TenantID                string  `json:"tenantId"`
	TokenFilePath           string  `json:"tokenFilePath"`
	AccountKeyConfigured    bool    `json:"accountKeyConfigured"`
	SASTokenConfigured      bool    `json:"sasTokenConfigured"`
}

// BlobStoreUsageSnapshot is a cached inventory snapshot.
type BlobStoreUsageSnapshot struct {
	Usage         map[string]BlobStoreUsage `json:"usage"`
	CalculatedAt  time.Time                 `json:"calculatedAt"`
	MaxAgeSeconds int64                     `json:"maxAgeSeconds"`
}

// BlobStoreUsage contains decimal-string counters to avoid integer overflow.
type BlobStoreUsage struct {
	BlobCount            string `json:"blobCount"`
	TotalBytes           string `json:"totalBytes"`
	PendingDeletionCount string `json:"pendingDeletionCount"`
	PendingDeletionBytes string `json:"pendingDeletionBytes"`
}

// BlobStoreProbeResult contains the outcome of a backend read/write probe.
type BlobStoreProbeResult struct {
	OK        bool             `json:"ok"`
	ObjectKey *string          `json:"objectKey"`
	Message   *string          `json:"message"`
	Summary   BlobStoreSummary `json:"summary"`
}

// BlobStoreSummary describes the store state observed by a probe.
type BlobStoreSummary struct {
	Name         string  `json:"name"`
	Endpoint     *string `json:"endpoint"`
	Region       *string `json:"region"`
	Bucket       *string `json:"bucket"`
	Path         *string `json:"path"`
	ResolvedPath *string `json:"resolvedPath"`
	State        *string `json:"state"`
	BucketExists bool    `json:"bucketExists"`
	ObjectCount  int64   `json:"objectCount"`
	TotalSize    int64   `json:"totalSize"`
	Message      *string `json:"message"`
}

// ManagementError is the JSON error shape used by management endpoints.
type ManagementError struct {
	Message string `json:"message"`
}
