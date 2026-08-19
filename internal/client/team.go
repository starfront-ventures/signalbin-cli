package client

import "context"

type TeamMember struct {
	UserID    string `json:"userID"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	CreatedAt int64  `json:"createdAt"`
}

type WorkspaceInvite struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspaceID"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	ExpiresAt   int64  `json:"expiresAt"`
	CreatedAt   int64  `json:"createdAt"`
}

type TeamOverview struct {
	Members        []TeamMember      `json:"members"`
	PendingInvites []WorkspaceInvite `json:"pendingInvites"`
}

func (c *Client) GetTeam(ctx context.Context) (*TeamOverview, error) {
	var out TeamOverview
	if err := c.Get(ctx, "/api/v1/team", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type CreateTeamInviteResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	ExpiresAt int64  `json:"expiresAt"`
}

func (c *Client) CreateTeamInvite(ctx context.Context, email, role string) (*CreateTeamInviteResponse, error) {
	body := map[string]string{"email": email}
	if role != "" {
		body["role"] = role
	}
	var out CreateTeamInviteResponse
	if err := c.Post(ctx, "/api/v1/team/invites", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateTeamMemberRole(ctx context.Context, userID, role string) (*TeamMember, error) {
	var out TeamMember
	body := map[string]string{"role": role}
	if err := c.Patch(ctx, "/api/v1/team/members/"+userID, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) RemoveTeamMember(ctx context.Context, userID string) error {
	return c.Delete(ctx, "/api/v1/team/members/"+userID)
}
