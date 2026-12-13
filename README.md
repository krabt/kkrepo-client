# kkRepo Go SDK

English | [简体中文](./README.zh-CN.md)

A Go SDK for the kkRepo management API and Docker Registry V2 / OCI endpoints.
It uses [`resty.dev/v3`](https://pkg.go.dev/resty.dev/v3), a shared HTTP client,
and a dedicated sub-client for each API module.

## Requirements

- Go 1.27.4 or newer
- A kkRepo server and credentials for the APIs you plan to use

## Install

```sh
go get github.com/krabt/kkrepo-client/kkrepo
```

## Quick start

The example reads connection details from environment variables, lists blob
stores, and does not embed credentials in source code:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/krabt/kkrepo-client/kkrepo"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	baseURL := os.Getenv("KKREPO_URL")
	username := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")
	if baseURL == "" || username == "" || password == "" {
		return errors.New("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := kkrepo.NewClient(baseURL, kkrepo.WithBasicAuth(username, password))
	stores, err := client.BlobStores.List(ctx)
	if err != nil {
		return fmt.Errorf("list blob stores: %w", err)
	}

	fmt.Printf("Found %d blob stores\n", len(stores.Stores))
	return nil
}
```

## API modules

All modules share the top-level client's configuration and transport. Each
OpenAPI file documents the corresponding API contract.

| Module | Sub-client | OpenAPI |
| --- | --- | --- |
| Blob stores | `client.BlobStores` | [blob-stores](./docs/api/blob-stores.openapi.yaml) |
| Cleanup | `client.Cleanup` | [cleanup](./docs/api/cleanup.openapi.yaml) |
| Docker Registry V2 / OCI | `client.DockerRegistry` | [docker-registry-v2](./docs/api/docker-registry-v2.openapi.yaml) |
| Nexus migration | `client.NexusMigration` | [nexus-migration](./docs/api/nexus-migration.openapi.yaml) |
| Repositories | `client.Repositories` | [repositories](./docs/api/repositories.openapi.yaml) |
| Routing rules | `client.RoutingRules` | [routing-rules](./docs/api/routing-rules.openapi.yaml) |
| Security | `client.Security` | [security](./docs/api/security.openapi.yaml) |
| Security scanning | `client.SecurityScanning` | [security-scanning](./docs/api/security-scanning.openapi.yaml) |
| System management | `client.SystemManagement` | [system-management](./docs/api/system-management.openapi.yaml) |

Optional request fields use pointers where needed to distinguish omitted values
from explicit `false`, `0`, or empty strings. Treat credentials and API tokens
as secrets: some create operations return a token that must be stored securely
and never written to logs.

## TLS certificate verification

HTTPS certificate and hostname verification are enabled by default. For local
development against a trusted server with a self-signed certificate, opt out
explicitly:

```go
client := kkrepo.NewClient(
    baseURL,
    kkrepo.WithBasicAuth(username, password),
    kkrepo.WithInsecureSkipVerify(),
)
```

This disables certificate and hostname verification and makes connections
vulnerable to man-in-the-middle attacks. Do not use it in production; prefer
configuring a trusted CA. If you provide a custom HTTP transport, configure its
TLS settings directly when that transport does not expose a TLS configuration.

The client supports both HTTP and HTTPS. The Resty warning for BasicAuth over
HTTP is suppressed, but HTTP does not encrypt credentials; use HTTPS on
untrusted networks.

## Errors and response bodies

Requests accept a `context.Context`. Non-success HTTP responses are returned as
`*kkrepo.APIError`, which includes request metadata and the response body. Handle
error details carefully and avoid logging sensitive response content. Docker
Registry methods that return a streaming response body transfer ownership to
the caller; close the body after use.

## Verification

Run the test suite and static checks:

```sh
go test ./...
go vet ./...
```

Live-server integration checks read `KKREPO_URL`, `KKREPO_ADMIN`, and
`KKREPO_PASSWORD`; they skip when the required configuration is absent.
`KKREPO_INSECURE` is an optional boolean, defaulting to `false`; it only applies
to HTTPS URLs and has no effect on plain HTTP. To run the manual read-only verification program:

```sh
export KKREPO_URL="https://your-kkrepo-host"
export KKREPO_ADMIN="your-admin-user"
export KKREPO_PASSWORD="<retrieve securely>"
# Optional; use only for trusted development servers with self-signed certificates.
export KKREPO_INSECURE="true"
go run .
```

The manual check lists blob stores and prints their names, types, paths, and the
total count. Set credentials through a secure environment or secret manager;
never commit them to source control.

See the [SDK development guide](./docs/SDK_DEVELOPMENT.md) for module design,
implementation conventions, and testing guidance.
