// Package client is a typed HTTP client for the SignalBin /api/v1 REST API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// APIError is returned for any non-2xx response. It carries the raw error
// code from the API's {"error": "<code>"} body so callers (and the CLI's
// output layer) can react to specific codes without string-matching.
type APIError struct {
	StatusCode    int
	Code          string
	RequiredScope string
	Raw           map[string]any
}

func (e *APIError) Error() string {
	if e.RequiredScope != "" {
		return fmt.Sprintf("%s (status %d, requires scope %s)", e.Code, e.StatusCode, e.RequiredScope)
	}
	return fmt.Sprintf("%s (status %d)", e.Code, e.StatusCode)
}

// Client is a thin, typed wrapper over SignalBin's bearer-authed /api/v1 API.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
	// StreamClient has no fixed overall Timeout, unlike HTTPClient - used for
	// GetRaw's long-lived SSE connections and file downloads, which must be
	// bounded only by the caller's context, not an arbitrary total deadline.
	StreamClient *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		BaseURL:      strings.TrimRight(baseURL, "/"),
		Token:        token,
		HTTPClient:   &http.Client{Timeout: 30 * time.Second},
		StreamClient: &http.Client{},
	}
}

func (c *Client) url(path string, query url.Values) string {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return u
}

// do executes a request and decodes a JSON response body into out (skipped
// if out is nil, e.g. for 204 No Content responses).
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.url(path, query), reqBody)
	if err != nil {
		return err
	}
	if c.Token == "" {
		return fmt.Errorf("no API token configured - run `signalbin auth login` first")
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		return c.parseError(resp)
	}

	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func (c *Client) parseError(resp *http.Response) error {
	apiErr := &APIError{StatusCode: resp.StatusCode, Code: "unknown_error"}
	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err == nil {
		apiErr.Raw = raw
		if code, ok := raw["error"].(string); ok {
			apiErr.Code = code
		}
		if scope, ok := raw["requiredScope"].(string); ok {
			apiErr.RequiredScope = scope
		}
	}
	return apiErr
}

// Get performs a GET request and decodes the response into out.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.do(ctx, http.MethodGet, path, query, nil, out)
}

// Post performs a POST request with a JSON body and decodes the response into out.
func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	return c.do(ctx, http.MethodPost, path, nil, body, out)
}

// Patch performs a PATCH request with a JSON body and decodes the response into out.
func (c *Client) Patch(ctx context.Context, path string, body, out any) error {
	return c.do(ctx, http.MethodPatch, path, nil, body, out)
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, path string) error {
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil)
}

// GetRaw performs a GET request and returns the raw response for streaming
// consumers (SSE, file downloads) that can't be decoded as a single JSON value.
func (c *Client) GetRaw(ctx context.Context, path string, query url.Values) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url(path, query), nil)
	if err != nil {
		return nil, err
	}
	if c.Token == "" {
		return nil, fmt.Errorf("no API token configured - run `signalbin auth login` first")
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.StreamClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	if resp.StatusCode >= 400 {
		defer func() { _ = resp.Body.Close() }()
		return nil, c.parseError(resp)
	}
	return resp, nil
}
