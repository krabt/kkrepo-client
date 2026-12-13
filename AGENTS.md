# Agent Instructions

## Project overview

- This repository is a Go SDK for kkRepo management APIs and Docker Registry V2 / OCI.
- The Go version is declared in `go.mod` (`go 1.27.4`).
- Treat `docs/api/*.openapi.yaml` as the source of truth for paths, parameters, models, and success status codes.
- The bilingual user documentation is `README.md` (English) and `README.zh-CN.md` (Simplified Chinese). Keep both aligned when changing public behavior.

## Architecture

- `kkrepo/client.go` exposes the top-level client and assembles module sub-clients.
- Add API modules under `kkrepo/pkg/<module>` and expose them through `kkrepo.Client`.
- Use the shared `kkrepo/pkg/client` transport, which is based on `resty.dev/v3`; do not create an independent HTTP client inside a module.
- Use `Client.Do` for JSON APIs. Use `Client.DoRaw` for streamed or non-JSON responses and close successful response bodies.
- Return errors to callers; do not silently ignore unexpected status codes or response-processing failures.

## Security

- Never put credentials, tokens, or real server details in source code, fixtures, logs, or documentation.
- Use `KKREPO_URL`, `KKREPO_ADMIN`, and `KKREPO_PASSWORD` for API integration checks. `KKREPO_INSECURE` is an optional boolean that enables the development-only TLS verification opt-out.
- TLS certificate verification is enabled by default. `kkrepo.WithInsecureSkipVerify()` is an explicit development-only opt-out for HTTPS URLs; it has no effect on plain HTTP and must not be used as a production default.
- Live integration tests must remain read-only by default. Only run mutating API tests against a dedicated disposable test instance with explicit authorization and safeguards.

## Tests and validation

- Do not use `httptest`. For isolated unit tests, use the custom `RoundTripper` helpers in `kkrepo/internal/testutil`.
- Integration tests should call the configured real service and skip when all required environment variables are unset. Fail clearly when only part of the required configuration is present.
- Before running the full suite, consider whether integration-test environment variables are set; `go test ./...` can make real network requests when they are.
- Run offline tests with service configuration unset:

  ```sh
  env -u KKREPO_URL -u KKREPO_ADMIN -u KKREPO_PASSWORD \
    -u KKREPO_INSECURE \
    go test ./...
  ```

- Run formatting and static checks after Go changes:

  ```sh
  gofmt -w <changed-go-files>
  go vet ./...
  ```

- Prefer focused package tests while iterating; run the full suite when safe and authorized.
