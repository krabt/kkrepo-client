package testutil

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

type RoundTripFunc func(*http.Request) (*http.Response, error)

func (fn RoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func NewHTTPClient(roundTrip RoundTripFunc) *http.Client {
	return &http.Client{Transport: roundTrip}
}

func NewResponse(request *http.Request, statusCode int, body string) *http.Response {
	header := make(http.Header)
	if body != "" {
		header.Set("Content-Type", "application/json")
	}
	return &http.Response{
		Status:        fmt.Sprintf("%d %s", statusCode, http.StatusText(statusCode)),
		StatusCode:    statusCode,
		Header:        header,
		Body:          io.NopCloser(strings.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       request,
	}
}
