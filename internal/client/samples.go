package client

import "context"

type SampleEventSummary struct {
	Event         string `json:"event"`
	SourceVersion string `json:"sourceVersion"`
}

type SampleProvider struct {
	Provider string                `json:"provider"`
	Events   []SampleEventSummary  `json:"events"`
}

type CustomSample struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Headers     map[string]string `json:"headers"`
	ContentType string            `json:"contentType"`
	Body        string            `json:"body"`
	CreatedAt   string            `json:"createdAt"`
	UpdatedAt   string            `json:"updatedAt"`
}

type CustomSampleInput struct {
	Name        string            `json:"name"`
	Headers     map[string]string `json:"headers,omitempty"`
	ContentType string            `json:"contentType,omitempty"`
	Body        string            `json:"body,omitempty"`
}

type Sample struct {
	Provider      string            `json:"provider"`
	Event         string            `json:"event"`
	SourceVersion string            `json:"sourceVersion"`
	FetchedAt     string            `json:"fetchedAt"`
	Headers       map[string]string `json:"headers"`
	Body          any               `json:"body"`
}

type ListSamplesResponse struct {
	Providers []SampleProvider `json:"providers"`
	Custom    []CustomSample   `json:"custom"`
}

func (c *Client) ListSamples(ctx context.Context) (*ListSamplesResponse, error) {
	var out ListSamplesResponse
	if err := c.Get(ctx, "/api/v1/samples", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSample fetches one sample's full body/headers. If provider is "custom",
// event holds the custom sample's id and the response decodes as a
// CustomSample instead - callers should check which fields came back.
func (c *Client) GetSample(ctx context.Context, provider, event string) (*Sample, error) {
	var out Sample
	if err := c.Get(ctx, "/api/v1/samples/"+provider+"/"+event, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateCustomSample(ctx context.Context, in CustomSampleInput) (*CustomSample, error) {
	var out CustomSample
	if err := c.Post(ctx, "/api/v1/samples/custom", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateCustomSample(ctx context.Context, id string, in CustomSampleInput) (*CustomSample, error) {
	var out CustomSample
	if err := c.Patch(ctx, "/api/v1/samples/custom/"+id, in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteCustomSample(ctx context.Context, id string) error {
	return c.Delete(ctx, "/api/v1/samples/custom/"+id)
}

type SendSampleResponse struct {
	EndpointID string `json:"endpointID"`
	EventID    string `json:"eventID"`
	Provider   string `json:"provider"`
	Event      string `json:"event"`
}

func (c *Client) SendSample(ctx context.Context, provider, event, endpointID string) (*SendSampleResponse, error) {
	var out SendSampleResponse
	body := map[string]string{"endpointID": endpointID}
	if err := c.Post(ctx, "/api/v1/webhooks/samples/"+provider+"/"+event+"/send", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
