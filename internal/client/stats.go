package client

import "context"

type WorkspaceStats struct {
	RequestsToday  int64 `json:"requestsToday"`
	BytesToday     int64 `json:"bytesToday"`
	CreditBytes    int64 `json:"creditBytes"`
	StoredWebhooks int64 `json:"storedWebhooks"`
}

func (c *Client) GetStats(ctx context.Context) (*WorkspaceStats, error) {
	var out WorkspaceStats
	if err := c.Get(ctx, "/api/v1/stats", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
