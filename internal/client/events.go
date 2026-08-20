package client

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// WebhookEventMsg is one `event: webhook` message from the SSE stream:
// {"eventID": "...", "endpointID": "..."}.
type WebhookEventMsg struct {
	EventID    string
	EndpointID string
}

// StreamEvents connects to GET /api/v1/events?endpoint=<id> and calls onEvent
// for every `event: webhook` message received, until ctx is cancelled or the
// connection drops (in which case it returns the error). While connected,
// the server shows a read-only "CLI (label)" destination on this endpoint;
// it disappears a few seconds after the connection closes.
func (c *Client) StreamEvents(ctx context.Context, endpointID, label string, onEvent func(WebhookEventMsg)) error {
	q := url.Values{"endpoint": {endpointID}}
	if label != "" {
		q.Set("label", label)
	}
	resp, err := c.GetRaw(ctx, "/api/v1/events", q)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	reader := bufio.NewReader(resp.Body)
	var eventName string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				return fmt.Errorf("event stream closed: %w", err)
			}
		}
		line = strings.TrimRight(line, "\r\n")

		switch {
		case strings.HasPrefix(line, "event: "):
			eventName = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data := strings.TrimPrefix(line, "data: ")
			if eventName == "webhook" {
				var payload struct {
					EventID    string `json:"eventID"`
					EndpointID string `json:"endpointID"`
				}
				if err := json.Unmarshal([]byte(data), &payload); err == nil && payload.EventID != "" {
					onEvent(WebhookEventMsg{EventID: payload.EventID, EndpointID: payload.EndpointID})
				}
			}
		case line == "":
			eventName = ""
		}
	}
}
