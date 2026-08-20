// Package forward delivers a captured webhook to a local target URL for
// `signalbin listen`. Unlike the server's own destination fan-out, the
// target here is expected to be on the caller's own machine (localhost or a
// LAN address) - that's the whole point of `listen` - so there is no
// SSRF/private-address guard. What it does mirror from the server side is
// stripping hop-by-hop headers that would be wrong to replay onto a new
// connection.
package forward

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// hopByHopHeaders are connection-scoped and must never be copied onto a new
// outbound request - a captured Content-Length or Host is meaningless (and
// actively wrong) on a fresh connection to a different target.
var hopByHopHeaders = map[string]bool{
	"connection":        true,
	"content-length":    true,
	"host":              true,
	"keep-alive":        true,
	"te":                true,
	"trailer":           true,
	"transfer-encoding": true,
	"upgrade":           true,
}

func isHopByHop(name string) bool {
	lower := strings.ToLower(name)
	if hopByHopHeaders[lower] {
		return true
	}
	return strings.HasPrefix(lower, "proxy-")
}

type Options struct {
	Method       string // override; empty preserves the captured method
	StripHeaders []string
	AddHeaders   map[string]string
	Timeout      time.Duration
}

type Result struct {
	StatusCode int
	DurationMs int64
	Err        error
}

// Deliver sends the captured method/headers/body to targetURL, applying
// hop-by-hop stripping plus the caller's --strip/--add flags. It never
// returns a transport error as err - that's reported inside Result.Err so
// callers can record it exactly like the server's own replay recording does.
func Deliver(ctx context.Context, targetURL, method string, headers map[string]string, body []byte, opts Options) Result {
	start := time.Now()

	m := method
	if opts.Method != "" {
		m = opts.Method
	}
	req, err := http.NewRequestWithContext(ctx, m, targetURL, bytes.NewReader(body))
	if err != nil {
		return Result{Err: fmt.Errorf("build request: %w", err)}
	}

	strip := make(map[string]bool, len(opts.StripHeaders))
	for _, h := range opts.StripHeaders {
		strip[strings.ToLower(h)] = true
	}
	for k, v := range headers {
		if isHopByHop(k) || strip[strings.ToLower(k)] {
			continue
		}
		req.Header.Set(k, v)
	}
	for k, v := range opts.AddHeaders {
		req.Header.Set(k, v)
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	httpClient := &http.Client{Timeout: timeout}

	resp, err := httpClient.Do(req)
	duration := time.Since(start).Milliseconds()
	if err != nil {
		return Result{DurationMs: duration, Err: err}
	}
	defer func() { _ = resp.Body.Close() }()
	return Result{StatusCode: resp.StatusCode, DurationMs: duration}
}
