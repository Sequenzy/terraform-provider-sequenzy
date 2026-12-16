package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// WebhookSigningSecretMeta represents non-secret metadata for a webhook signing secret.
type WebhookSigningSecretMeta struct {
	ID        string `json:"id"`
	Prefix    string `json:"prefix"`
	CreatedAt string `json:"createdAt"`
}

// Webhook represents a Sequenzy outbound webhook endpoint returned by /webhooks endpoints.
type Webhook struct {
	ID                  string                     `json:"id"`
	Name                string                     `json:"name"`
	URL                 string                     `json:"url"`
	Status              string                     `json:"status"`
	Events              []string                   `json:"events"`
	SigningSecret       string                     `json:"signingSecret,omitempty"`
	SigningSecrets      []WebhookSigningSecretMeta `json:"signingSecrets,omitempty"`
	ConsecutiveFailures int64                      `json:"consecutiveFailures"`
	CreatedAt           string                     `json:"createdAt"`
	UpdatedAt           string                     `json:"updatedAt"`
}

// CreateWebhookRequest is the request payload for POST /webhooks.
type CreateWebhookRequest struct {
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Events []string `json:"events,omitempty"`
}

// UpdateWebhookRequest is the request payload for PATCH /webhooks/{id}.
type UpdateWebhookRequest struct {
	Name   *string   `json:"name,omitempty"`
	URL    *string   `json:"url,omitempty"`
	Events *[]string `json:"events,omitempty"`
	Status *string   `json:"status,omitempty"`
}

type listWebhooksResponse struct {
	Success  bool      `json:"success"`
	Webhooks []Webhook `json:"webhooks"`
}

type singleWebhookResponse struct {
	Success bool     `json:"success"`
	Webhook *Webhook `json:"webhook"`
}

// ListWebhooks retrieves all outbound webhooks via GET /webhooks.
func (c *Client) ListWebhooks(ctx context.Context) ([]Webhook, error) {
	var resp listWebhooksResponse
	if err := c.doJSON(ctx, http.MethodGet, "/webhooks", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Webhooks, nil
}

// GetWebhook retrieves a single outbound webhook by ID using GET /webhooks
// (no single-item GET endpoint exists). Returns an *APIError with status 404 when not found.
func (c *Client) GetWebhook(ctx context.Context, id string) (*Webhook, error) {
	items, err := c.ListWebhooks(ctx)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			found := items[i]
			return &found, nil
		}
	}
	return nil, &APIError{
		StatusCode: http.StatusNotFound,
		Method:     http.MethodGet,
		Path:       "/webhooks",
		Message:    fmt.Sprintf("Webhook %q not found", id),
	}
}

// CreateWebhook creates a new outbound webhook via POST /webhooks.
// The response includes SigningSecret once at creation time.
func (c *Client) CreateWebhook(ctx context.Context, req CreateWebhookRequest) (*Webhook, error) {
	var resp singleWebhookResponse
	if err := c.doJSON(ctx, http.MethodPost, "/webhooks", req, &resp); err != nil {
		return nil, err
	}
	if resp.Webhook == nil {
		return nil, fmt.Errorf("sequenzy API POST /webhooks returned empty webhook")
	}
	return resp.Webhook, nil
}

// UpdateWebhook updates an outbound webhook via PATCH /webhooks/{id}.
func (c *Client) UpdateWebhook(ctx context.Context, id string, req UpdateWebhookRequest) (*Webhook, error) {
	var resp singleWebhookResponse
	path := "/webhooks/" + url.PathEscape(id)
	if err := c.doJSON(ctx, http.MethodPatch, path, req, &resp); err != nil {
		return nil, err
	}
	if resp.Webhook == nil {
		return nil, fmt.Errorf("sequenzy API PATCH %s returned empty webhook", path)
	}
	return resp.Webhook, nil
}

// DeleteWebhook deletes an outbound webhook via DELETE /webhooks/{id}.
func (c *Client) DeleteWebhook(ctx context.Context, id string) error {
	path := "/webhooks/" + url.PathEscape(id)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil)
}
