package client

import "context"

type EndpointMockRule struct {
	ID                  string `json:"id"`
	EndpointID          string `json:"endpointID"`
	MatchMethod         string `json:"matchMethod"`
	MatchPathPrefix     string `json:"matchPathPrefix"`
	StatusCode          int    `json:"statusCode"`
	ResponseBody        string `json:"responseBody"`
	ResponseContentType string `json:"responseContentType"`
	DelayMs             int    `json:"delayMs"`
	Enabled             bool   `json:"enabled"`
	Ordinal             int    `json:"ordinal"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
}

// MockRuleInput is a full-replace body: an omitted field is written as its
// zero value on both create and update, not left alone. Callers doing an
// "update one field" operation must fetch the existing rule first and copy
// every other field across.
type MockRuleInput struct {
	MatchMethod         string `json:"matchMethod"`
	MatchPathPrefix     string `json:"matchPathPrefix"`
	StatusCode          int    `json:"statusCode"`
	ResponseBody        string `json:"responseBody"`
	ResponseContentType string `json:"responseContentType,omitempty"`
	DelayMs             int    `json:"delayMs"`
	Enabled             bool   `json:"enabled"`
}

type mockRuleListResponse struct {
	Items []EndpointMockRule `json:"items"`
}

func (c *Client) ListMockRules(ctx context.Context, endpointID string) ([]EndpointMockRule, error) {
	var out mockRuleListResponse
	if err := c.Get(ctx, "/api/v1/endpoints/"+endpointID+"/mock-rules", nil, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

func (c *Client) CreateMockRule(ctx context.Context, endpointID string, in MockRuleInput) (*EndpointMockRule, error) {
	var out EndpointMockRule
	if err := c.Post(ctx, "/api/v1/endpoints/"+endpointID+"/mock-rules", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateMockRule(ctx context.Context, endpointID, ruleID string, in MockRuleInput) (*EndpointMockRule, error) {
	var out EndpointMockRule
	if err := c.Patch(ctx, "/api/v1/endpoints/"+endpointID+"/mock-rules/"+ruleID, in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteMockRule(ctx context.Context, endpointID, ruleID string) error {
	return c.Delete(ctx, "/api/v1/endpoints/"+endpointID+"/mock-rules/"+ruleID)
}

func (c *Client) SwapMockRuleOrdinal(ctx context.Context, endpointID, ruleID, withRuleID string) ([]EndpointMockRule, error) {
	var out mockRuleListResponse
	body := map[string]string{"withRuleID": withRuleID}
	if err := c.Post(ctx, "/api/v1/endpoints/"+endpointID+"/mock-rules/"+ruleID+"/swap", body, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}
