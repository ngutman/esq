package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ngutman/esq/internal/config"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestDo_RejectsOversizedResponse(t *testing.T) {
	c, err := New("https://search.example.com", config.Auth{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	oversized := bytes.Repeat([]byte("a"), maxResponseBytes+1)
	c.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(oversized)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	_, status, err := c.Do(context.Background(), http.MethodGet, "/_search", nil)
	if err == nil {
		t.Fatal("expected error for oversized response")
	}
	if status != http.StatusOK {
		t.Fatalf("expected status 200, got %d", status)
	}
	if !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDo_AuthHeadersAndErrors(t *testing.T) {
	tests := []struct {
		name       string
		auth       config.Auth
		wantHeader string
		wantValue  string
	}{
		{
			name:       "basic",
			auth:       config.Auth{Type: "basic", Username: "u", Password: "p"},
			wantHeader: "Authorization",
			wantValue:  "Basic " + base64.StdEncoding.EncodeToString([]byte("u:p")),
		},
		{
			name:       "bearer",
			auth:       config.Auth{Type: "bearer", Token: "tok"},
			wantHeader: "Authorization",
			wantValue:  "Bearer tok",
		},
		{
			name:       "api_key pair",
			auth:       config.Auth{Type: "api_key", APIKey: "id:secret"},
			wantHeader: "Authorization",
			wantValue:  "ApiKey " + base64.StdEncoding.EncodeToString([]byte("id:secret")),
		},
		{
			name:       "custom header",
			auth:       config.Auth{Type: "header", HeaderName: "X-Custom", HeaderValue: "val"},
			wantHeader: "X-Custom",
			wantValue:  "val",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, err := New("search.example.com", tc.auth)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			var got string
			c.HTTPClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					got = req.Header.Get(tc.wantHeader)
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
						Header:     make(http.Header),
					}, nil
				}),
			}
			if _, _, err := c.Do(context.Background(), http.MethodGet, "/", nil); err != nil {
				t.Fatalf("Do: %v", err)
			}
			if got != tc.wantValue {
				t.Fatalf("header %s = %q, want %q", tc.wantHeader, got, tc.wantValue)
			}
		})
	}
}

func TestDetectEngine(t *testing.T) {
	var osInfo ClusterInfo
	osInfo.Version.Distribution = "opensearch"
	osInfo.Version.Number = "2.17.0"
	if got := DetectEngine(osInfo); got.Engine != "opensearch" || got.Version != "2.17.0" {
		t.Fatalf("unexpected opensearch detection: %+v", got)
	}

	var esInfo ClusterInfo
	esInfo.Tagline = "You Know, for Search"
	esInfo.Version.Number = "8.15.0"
	if got := DetectEngine(esInfo); got.Engine != "elasticsearch" || got.Version != "8.15.0" {
		t.Fatalf("unexpected elasticsearch detection: %+v", got)
	}
}
