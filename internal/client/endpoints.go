package client

import (
	"context"
	"fmt"
)

type Endpoint struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	Enabled        bool   `json:"enabled"`
	CreatedAt      string `json:"createdAt"`
	HasSecret      bool   `json:"hasSecret"`
	SecretPreview  string `json:"secretPreview,omitempty"`
	ReceiverSecret string `json:"receiverSecret,omitempty"`
	ForwardUrl     string `json:"forwardUrl,omitempty"`
}

type EndpointDetail struct {
	Endpoint
	Destinations []EndpointDestination `json:"destinations"`
}

type EndpointCreateInput struct {
	Name string `json:"name"`
	Slug string `json:"slug,omitempty"`
}

type EndpointUpdateInput struct {
	Name       *string `json:"name,omitempty"`
	Slug       *string `json:"slug,omitempty"`
	Enabled    *bool   `json:"enabled,omitempty"`
	ForwardUrl *string `json:"forwardUrl,omitempty"`
}

func (c *Client) ListEndpoints(ctx context.Context) ([]Endpoint, error) {
	// The live API wraps the list in {"items": [...]}, unlike its own
	// OpenAPI spec (which documents a bare array) - matching actual behavior.
	var out struct {
		Items []Endpoint `json:"items"`
	}
	if err := c.Get(ctx, "/api/v1/endpoints", nil, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

func (c *Client) CreateEndpoint(ctx context.Context, in EndpointCreateInput) (*Endpoint, error) {
	var out Endpoint
	if err := c.Post(ctx, "/api/v1/endpoints", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetEndpoint(ctx context.Context, id string) (*EndpointDetail, error) {
	var out EndpointDetail
	if err := c.Get(ctx, "/api/v1/endpoints/"+id, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateEndpoint(ctx context.Context, id string, in EndpointUpdateInput) (*Endpoint, error) {
	var out Endpoint
	if err := c.Patch(ctx, "/api/v1/endpoints/"+id, in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteEndpoint(ctx context.Context, id string) error {
	return c.Delete(ctx, "/api/v1/endpoints/"+id)
}

func (c *Client) ClearEndpointSecret(ctx context.Context, id string) (*Endpoint, error) {
	var out Endpoint
	if err := c.do(ctx, "DELETE", "/api/v1/endpoints/"+id+"/secret", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) RotateEndpointSecret(ctx context.Context, id string) (*Endpoint, error) {
	var out Endpoint
	if err := c.Post(ctx, fmt.Sprintf("/api/v1/endpoints/%s/secret/rotate", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type WebhookEvent struct {
	ID          string `json:"id"`
	Method      string `json:"method"`
	Path        string `json:"path"`
	Status      int    `json:"status"`
	BodyType    string `json:"bodyType"`
	Bytes       int64  `json:"bytes"`
	ReceivedAt  string `json:"receivedAt"`
	Attachments int    `json:"attachments"`
}

// TestEndpointResult is what POST /endpoints/{id}/test actually returns -
// not a WebhookEvent as its OpenAPI doc claims, but a ready-to-run curl
// command plus the id of the synthetic event it will record.
type TestEndpointResult struct {
	Command    string `json:"command"`
	EndpointID string `json:"endpointID"`
	EventID    string `json:"eventID"`
}

func (c *Client) TestEndpoint(ctx context.Context, id string) (*TestEndpointResult, error) {
	var out TestEndpointResult
	if err := c.Post(ctx, "/api/v1/endpoints/"+id+"/test", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
