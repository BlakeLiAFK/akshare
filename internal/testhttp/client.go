// Package testhttp provides offline HTTP fixtures for integration-style tests.
package testhttp

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-resty/resty/v2"
)

type transport func(*http.Request) (int, string, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	status, body, err := f(r)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// Stub replaces the shared client for a non-parallel test and restores it on cleanup.
func Stub(t testing.TB, fn func(*http.Request) (int, string, error)) {
	t.Helper()
	previous := utils.HTTPClient
	t.Cleanup(func() { utils.HTTPClient = previous })
	utils.HTTPClient = resty.New().SetTransport(transport(fn))
}
