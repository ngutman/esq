package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ngutman/esq/internal/config"
)

type Client struct {
	Endpoint   string
	HTTPClient *http.Client
	Auth       config.Auth
	UserAgent  string
}

type ClusterInfo struct {
	Name        string `json:"name,omitempty"`
	ClusterName string `json:"cluster_name,omitempty"`
	Version     struct {
		Number       string `json:"number,omitempty"`
		Distribution string `json:"distribution,omitempty"`
	} `json:"version,omitempty"`
	Tagline string `json:"tagline,omitempty"`
}

type EngineInfo struct {
	Engine  string `json:"engine"`
	Version string `json:"version,omitempty"`
}

func New(endpoint string, auth config.Auth) (*Client, error) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil, fmt.Errorf("missing endpoint (set --endpoint, ESQ_ENDPOINT, or a profile endpoint)")
	}
	if !strings.Contains(endpoint, "://") {
		endpoint = "https://" + endpoint
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("parse endpoint: %w", err)
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	return &Client{
		Endpoint:   parsed.String(),
		Auth:       auth,
		UserAgent:  "esq/dev",
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (c *Client) URL(path string) string {
	base := strings.TrimRight(c.Endpoint, "/")
	if path == "" {
		return base
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return base + path
}

func (c *Client) NewRequest(ctx context.Context, method string, path string, body []byte) (*http.Request, error) {
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.URL(path), reader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	applyAuth(req, c.Auth)
	return req, nil
}

func applyAuth(req *http.Request, auth config.Auth) {
	switch strings.ToLower(strings.TrimSpace(auth.Type)) {
	case "basic":
		if auth.Username != "" || auth.Password != "" {
			req.SetBasicAuth(auth.Username, auth.Password)
		}
	case "bearer":
		if auth.Token != "" {
			req.Header.Set("Authorization", "Bearer "+auth.Token)
		}
	case "api_key", "apikey":
		if auth.APIKey != "" {
			if strings.Contains(auth.APIKey, ":") {
				encoded := base64.StdEncoding.EncodeToString([]byte(auth.APIKey))
				req.Header.Set("Authorization", "ApiKey "+encoded)
			} else {
				req.Header.Set("Authorization", "ApiKey "+auth.APIKey)
			}
		}
	case "header":
		if auth.HeaderName != "" && auth.HeaderValue != "" {
			req.Header.Set(auth.HeaderName, auth.HeaderValue)
		}
	}
}

const maxResponseBytes = 8 << 20

func (c *Client) Do(ctx context.Context, method string, path string, body any) ([]byte, int, error) {
	requestBody, err := marshalBody(body)
	if err != nil {
		return nil, 0, err
	}
	req, err := c.NewRequest(ctx, method, path, requestBody)
	if err != nil {
		return nil, 0, err
	}
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil {
		return nil, res.StatusCode, fmt.Errorf("read response: %w", err)
	}
	if res.StatusCode >= 400 {
		message := strings.TrimSpace(string(payload))
		if len(message) > 1000 {
			message = message[:1000] + "…"
		}
		return payload, res.StatusCode, fmt.Errorf("remote API error (%d): %s", res.StatusCode, message)
	}
	if len(payload) > maxResponseBytes {
		return nil, res.StatusCode, fmt.Errorf("response body exceeded %d bytes limit", maxResponseBytes)
	}
	return payload, res.StatusCode, nil
}

func marshalBody(body any) ([]byte, error) {
	switch typed := body.(type) {
	case nil:
		return nil, nil
	case []byte:
		return typed, nil
	case string:
		return []byte(typed), nil
	default:
		payload, err := json.Marshal(typed)
		if err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}
		return payload, nil
	}
}

func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	payload, _, err := c.Do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(payload, out); err != nil {
		return fmt.Errorf("decode json: %w", err)
	}
	return nil
}

func (c *Client) RootInfo(ctx context.Context) (ClusterInfo, error) {
	var info ClusterInfo
	if err := c.GetJSON(ctx, "/", &info); err != nil {
		return ClusterInfo{}, err
	}
	return info, nil
}

func (c *Client) ClusterHealth(ctx context.Context) (map[string]any, error) {
	var health map[string]any
	if err := c.GetJSON(ctx, "/_cluster/health", &health); err != nil {
		return nil, err
	}
	return health, nil
}

func DetectEngine(info ClusterInfo) EngineInfo {
	engine := "unknown"
	distribution := strings.ToLower(strings.TrimSpace(info.Version.Distribution))
	tagline := strings.ToLower(strings.TrimSpace(info.Tagline))
	switch {
	case distribution == "opensearch":
		engine = "opensearch"
	case strings.Contains(tagline, "you know, for search"):
		engine = "elasticsearch"
	case distribution == "elasticsearch":
		engine = "elasticsearch"
	}
	return EngineInfo{Engine: engine, Version: strings.TrimSpace(info.Version.Number)}
}
