package client

import "context"

// KindCLI marks a read-only destination row created by the server while a
// `listen` session is connected. It is never delivered to and cannot be
// created/updated/deleted through this client.
const KindCLI = "cli"

type EndpointDestination struct {
	ID           string            `json:"id"`
	EndpointID   string            `json:"endpointID"`
	Name         string            `json:"name"`
	URL          string            `json:"url"`
	Method       string            `json:"method"`
	StripHeaders []string          `json:"stripHeaders"`
	AddHeaders   map[string]string `json:"addHeaders"`
	Enabled      bool              `json:"enabled"`
	Kind         string            `json:"kind,omitempty"`
	CreatedAt    string            `json:"createdAt"`
	UpdatedAt    string            `json:"updatedAt"`
}

// DestinationInput is a full-replace body: an omitted stripHeaders/addHeaders
// clears it. Callers doing an "update one field" operation must fetch the
// existing destination first and copy every other field across.
type DestinationInput struct {
	Name         string            `json:"name"`
	URL          string            `json:"url"`
	Method       string            `json:"method,omitempty"`
	StripHeaders []string          `json:"stripHeaders,omitempty"`
	AddHeaders   map[string]string `json:"addHeaders,omitempty"`
	Enabled      bool              `json:"enabled"`
}

type destinationListResponse struct {
	Items []EndpointDestination `json:"items"`
}

func (c *Client) ListDestinations(ctx context.Context, endpointID string) ([]EndpointDestination, error) {
	var out destinationListResponse
	if err := c.Get(ctx, "/api/v1/endpoints/"+endpointID+"/destinations", nil, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

func (c *Client) CreateDestination(ctx context.Context, endpointID string, in DestinationInput) (*EndpointDestination, error) {
	var out EndpointDestination
	if err := c.Post(ctx, "/api/v1/endpoints/"+endpointID+"/destinations", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateDestination(ctx context.Context, endpointID, destinationID string, in DestinationInput) (*EndpointDestination, error) {
	var out EndpointDestination
	if err := c.Patch(ctx, "/api/v1/endpoints/"+endpointID+"/destinations/"+destinationID, in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteDestination(ctx context.Context, endpointID, destinationID string) error {
	return c.Delete(ctx, "/api/v1/endpoints/"+endpointID+"/destinations/"+destinationID)
}
