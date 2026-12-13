// Package client provides the shared HTTP client for kkRepo API services.
package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"resty.dev/v3"
)

// Option configures the HTTP client.
type Option func(*clientOptions)

type clientOptions struct {
	httpClient   *http.Client
	restyOptions []func(*resty.Client)
}

// WithBasicAuth configures HTTP Basic authentication.
func WithBasicAuth(username, password string) Option {
	return func(config *clientOptions) {
		config.restyOptions = append(config.restyOptions, func(client *resty.Client) {
			client.SetBasicAuth(username, password)
		})
	}
}

// WithInsecureSkipVerify disables TLS certificate verification.
// Use only in trusted development environments; it is vulnerable to
// man-in-the-middle attacks. It only applies to HTTPS base URLs; otherwise
// certificate verification remains unchanged.
func WithInsecureSkipVerify() Option {
	return WithRestyOption(func(client *resty.Client) {
		baseURL, err := url.Parse(client.BaseURL())
		if err != nil || !strings.EqualFold(baseURL.Scheme, "https") {
			return
		}

		tlsConfig := client.TLSClientConfig()
		if tlsConfig == nil {
			tlsConfig = &tls.Config{}
		} else {
			tlsConfig = tlsConfig.Clone()
		}
		tlsConfig.InsecureSkipVerify = true
		client.SetTLSClientConfig(tlsConfig)
	})
}

// WithHTTPClient replaces the underlying net/http client.
func WithHTTPClient(client *http.Client) Option {
	return func(config *clientOptions) {
		config.httpClient = client
	}
}

// WithRestyOption applies a custom configuration to the underlying Resty client.
func WithRestyOption(configure func(*resty.Client)) Option {
	return func(config *clientOptions) {
		if configure != nil {
			config.restyOptions = append(config.restyOptions, configure)
		}
	}
}

// Client executes requests against the kkRepo API.
type Client struct {
	httpClient *resty.Client
}

// NewClient creates an HTTP client for baseURL. Any path prefix in baseURL is
// preserved when API service paths are appended.
func NewClient(baseURL string, options ...Option) *Client {
	config := clientOptions{}
	for _, option := range options {
		if option != nil {
			option(&config)
		}
	}

	httpClient := resty.New()
	if config.httpClient != nil {
		httpClient = resty.NewWithClient(config.httpClient)
	}
	httpClient.SetBaseURL(strings.TrimRight(baseURL, "/") + "/")
	httpClient.SetHeader("Accept", "application/json")
	for _, option := range config.restyOptions {
		option(httpClient)
	}
	// Suppress only Resty's BasicAuth-over-HTTP warning; HTTP remains supported.
	httpClient.SetLoggerWarnLevel(true)

	return &Client{httpClient: httpClient}
}

// APIError describes a non-success response returned by the API.
type APIError struct {
	Method     string
	URL        string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s %s returned HTTP %d: %s", e.Method, e.URL, e.StatusCode, e.Body)
}

// Do executes an HTTP request and accepts only the listed success status codes.
func (c *Client) Do(
	ctx context.Context,
	method string,
	path string,
	body any,
	result any,
	successCodes ...int,
) error {
	request := c.httpClient.R().SetContext(ctx)
	if body != nil {
		request.SetBody(body)
	}
	if result != nil {
		request.SetResult(result)
	}

	response, err := request.Execute(method, path)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	for _, statusCode := range successCodes {
		if response.StatusCode() == statusCode {
			return nil
		}
	}

	return &APIError{
		Method:     method,
		URL:        response.Request.URL,
		StatusCode: response.StatusCode(),
		Body:       response.String(),
	}
}

// DoRaw executes a request without decoding its response body. On success, the
// caller owns and must close response.RawResponse.Body.
func (c *Client) DoRaw(
	ctx context.Context,
	method string,
	path string,
	headers http.Header,
	body io.Reader,
	successCodes ...int,
) (*resty.Response, error) {
	request := c.httpClient.R().SetContext(ctx).SetResponseDoNotParse(true)
	for name, values := range headers {
		request.SetHeader(name, strings.Join(values, ","))
	}
	if body != nil {
		request.SetBody(body)
	}

	response, err := request.Execute(method, path)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, path, err)
	}
	for _, statusCode := range successCodes {
		if response.StatusCode() == statusCode {
			return response, nil
		}
	}

	var responseBody []byte
	if response.RawResponse != nil && response.RawResponse.Body != nil {
		responseBody, err = io.ReadAll(response.RawResponse.Body)
		closeErr := response.RawResponse.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read error response from %s %s: %w", method, path, err)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close error response from %s %s: %w", method, path, closeErr)
		}
	}

	return nil, &APIError{
		Method:     method,
		URL:        response.Request.URL,
		StatusCode: response.StatusCode(),
		Body:       string(responseBody),
	}
}
