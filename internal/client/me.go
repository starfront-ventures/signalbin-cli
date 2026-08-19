package client

import "context"

type MeUser struct {
	Email         string `json:"email"`
	Name          string `json:"name"`
	EmailVerified bool   `json:"emailVerified"`
}

type MeWorkspace struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	Role          string `json:"role"`
	RetentionDays int    `json:"retentionDays"`
}

type MeToken struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Scopes     []string `json:"scopes"`
	ExpiresAt  *int64   `json:"expiresAt"`
	LastUsedAt *int64   `json:"lastUsedAt"`
}

type MeResponse struct {
	User      MeUser      `json:"user"`
	Workspace MeWorkspace `json:"workspace"`
	Token     MeToken     `json:"token"`
}

func (c *Client) GetMe(ctx context.Context) (*MeResponse, error) {
	var out MeResponse
	if err := c.Get(ctx, "/api/v1/me", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
