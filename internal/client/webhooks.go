package client

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
)

type WebhookListPage struct {
	Items      []WebhookEvent `json:"items"`
	NextCursor string         `json:"nextCursor"`
	HasMore    bool           `json:"hasMore"`
}

type ListWebhooksParams struct {
	Limit      int
	Cursor     string
	Method     string
	EndpointID string
}

func (c *Client) ListWebhooks(ctx context.Context, p ListWebhooksParams) (*WebhookListPage, error) {
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Cursor != "" {
		q.Set("cursor", p.Cursor)
	}
	if p.Method != "" {
		q.Set("method", p.Method)
	}
	if p.EndpointID != "" {
		q.Set("endpointID", p.EndpointID)
	}
	var out WebhookListPage
	if err := c.Get(ctx, "/api/v1/webhooks", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAllWebhooks auto-paginates ListWebhooks until hasMore is false.
func (c *Client) ListAllWebhooks(ctx context.Context, p ListWebhooksParams) ([]WebhookEvent, error) {
	var all []WebhookEvent
	for {
		page, err := c.ListWebhooks(ctx, p)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Items...)
		if !page.HasMore || page.NextCursor == "" {
			return all, nil
		}
		p.Cursor = page.NextCursor
	}
}

type WebhookFile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Bytes       int64  `json:"bytes"`
	DownloadURL string `json:"downloadURL"`
}

type WebhookDetail struct {
	ID         string            `json:"id"`
	EndpointID string            `json:"endpointID"`
	Method     string            `json:"method"`
	URL        string            `json:"url"`
	Status     int               `json:"status"`
	BodyType   string            `json:"bodyType"`
	ReceivedAt string            `json:"receivedAt"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	Files      []WebhookFile     `json:"files"`
}

func (c *Client) GetWebhook(ctx context.Context, id string) (*WebhookDetail, error) {
	var out WebhookDetail
	if err := c.Get(ctx, "/api/v1/webhooks/"+id, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type WebhookReplay struct {
	ID         string `json:"id"`
	EventID    string `json:"eventID"`
	TargetUrl  string `json:"targetUrl"`
	StatusCode int    `json:"statusCode"`
	Error      string `json:"error"`
	DurationMs int64  `json:"durationMs"`
	Source     string `json:"source"`
	CreatedAt  string `json:"createdAt"`
}

func (c *Client) ReplayWebhook(ctx context.Context, id, targetURL string) (*WebhookReplay, error) {
	var body any
	if targetURL != "" {
		body = map[string]string{"targetURL": targetURL}
	}
	var out WebhookReplay
	if err := c.Post(ctx, "/api/v1/webhooks/"+id+"/replay", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type webhookReplayListResponse struct {
	Items []WebhookReplay `json:"items"`
}

func (c *Client) ListWebhookReplays(ctx context.Context, id string) ([]WebhookReplay, error) {
	var out webhookReplayListResponse
	if err := c.Get(ctx, "/api/v1/webhooks/"+id+"/replays", nil, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

// RecordReplayInput reports a delivery the caller already performed itself
// (used by `listen`, which forwards to a target on the caller's own machine
// this server cannot dial). The server never dials TargetURL for this call.
type RecordReplayInput struct {
	TargetURL  string `json:"targetURL"`
	StatusCode *int   `json:"statusCode,omitempty"`
	DurationMs *int   `json:"durationMs,omitempty"`
	Error      string `json:"error,omitempty"`
}

func (c *Client) RecordWebhookReplay(ctx context.Context, id string, in RecordReplayInput) (*WebhookReplay, error) {
	var out WebhookReplay
	if err := c.Post(ctx, "/api/v1/webhooks/"+id+"/replays", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DownloadFile streams a captured attachment's raw bytes to w.
func (c *Client) DownloadFile(ctx context.Context, fileID string, w io.Writer) error {
	resp, err := c.GetRaw(ctx, "/api/v1/files/"+fileID+"/download", nil)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if _, err := io.Copy(w, resp.Body); err != nil {
		return fmt.Errorf("stream file: %w", err)
	}
	return nil
}
