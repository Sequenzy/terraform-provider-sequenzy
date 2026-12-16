package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// EmailBlock represents a block entry returned by transactional email details.
type EmailBlock struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Content string `json:"content"`
	Variant string `json:"variant,omitempty"`
}

// TransactionalTemplate represents a saved transactional email template from /transactional endpoints.
type TransactionalTemplate struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Slug        string       `json:"slug"`
	EmailID     string       `json:"emailId"`
	Labels      []string     `json:"labels"`
	Subject     *string      `json:"subject"`
	PreviewText *string      `json:"previewText"`
	Blocks      []EmailBlock `json:"blocks"`
	EmailPreset *string      `json:"emailPreset"`
	Enabled     bool         `json:"enabled"`
	ManagedBy   string       `json:"managedBy"`
	Variables   []string     `json:"variables"`
	CreatedAt   string       `json:"createdAt"`
	UpdatedAt   string       `json:"updatedAt"`
}

// ExtractRawHTML returns the raw HTML body when the template stores a single raw-HTML text block
// (matching buildHtmlEmailBlocks in Sequenzy API).
func (t *TransactionalTemplate) ExtractRawHTML() (string, bool) {
	if len(t.Blocks) == 1 && t.Blocks[0].Type == "text" && t.Blocks[0].Variant == "html" {
		return t.Blocks[0].Content, true
	}
	return "", false
}

// ListTransactionalOptions filters GET /transactional.
type ListTransactionalOptions struct {
	Search string
	Status string
	Label  string
}

// CreateTransactionalRequest is the request payload for POST /transactional.
type CreateTransactionalRequest struct {
	Name        string   `json:"name"`
	Slug        string   `json:"slug,omitempty"`
	Subject     string   `json:"subject"`
	PreviewText *string  `json:"previewText,omitempty"`
	HTML        string   `json:"html"`
	Enabled     *bool    `json:"enabled,omitempty"`
	Labels      []string `json:"labels,omitempty"`
}

// UpdateTransactionalRequest is the request payload for PATCH /transactional/{idOrSlug}.
type UpdateTransactionalRequest struct {
	Name           *string
	Subject        *string
	PreviewTextSet bool
	PreviewText    *string
	HTML           *string
	Enabled        *bool
	Labels         *[]string
}

// MarshalJSON serializes only specified fields, supporting explicit null for previewText.
func (r UpdateTransactionalRequest) MarshalJSON() ([]byte, error) {
	payload := make(map[string]any)
	if r.Name != nil {
		payload["name"] = *r.Name
	}
	if r.Subject != nil {
		payload["subject"] = *r.Subject
	}
	if r.PreviewTextSet {
		payload["previewText"] = r.PreviewText
	}
	if r.HTML != nil {
		payload["html"] = *r.HTML
	}
	if r.Enabled != nil {
		payload["enabled"] = *r.Enabled
	}
	if r.Labels != nil {
		payload["labels"] = *r.Labels
	}
	return json.Marshal(payload)
}

type listTransactionalResponse struct {
	Success       bool                    `json:"success"`
	Transactional []TransactionalTemplate `json:"transactional"`
}

type singleTransactionalResponse struct {
	Success       bool                   `json:"success"`
	Transactional *TransactionalTemplate `json:"transactional"`
}

// ListTransactional retrieves transactional templates via GET /transactional.
func (c *Client) ListTransactional(ctx context.Context, opts ListTransactionalOptions) ([]TransactionalTemplate, error) {
	params := url.Values{}
	if opts.Search != "" {
		params.Set("search", opts.Search)
	}
	if opts.Status != "" {
		params.Set("status", opts.Status)
	}
	if opts.Label != "" {
		params.Set("label", opts.Label)
	}

	path := "/transactional"
	if encoded := params.Encode(); encoded != "" {
		path += "?" + encoded
	}

	var resp listTransactionalResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Transactional, nil
}

// GetTransactional retrieves a transactional template by ID or slug via GET /transactional/{idOrSlug}.
func (c *Client) GetTransactional(ctx context.Context, idOrSlug string) (*TransactionalTemplate, error) {
	var resp singleTransactionalResponse
	path := "/transactional/" + url.PathEscape(idOrSlug)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	if resp.Transactional == nil {
		return nil, fmt.Errorf("sequenzy API GET %s returned empty transactional template", path)
	}
	return resp.Transactional, nil
}

// CreateTransactional creates a transactional template via POST /transactional.
func (c *Client) CreateTransactional(ctx context.Context, req CreateTransactionalRequest) (*TransactionalTemplate, error) {
	var resp singleTransactionalResponse
	if err := c.doJSON(ctx, http.MethodPost, "/transactional", req, &resp); err != nil {
		return nil, err
	}
	if resp.Transactional == nil {
		return nil, fmt.Errorf("sequenzy API POST /transactional returned empty transactional template")
	}
	return resp.Transactional, nil
}

// UpdateTransactional updates a transactional template via PATCH /transactional/{idOrSlug}.
func (c *Client) UpdateTransactional(ctx context.Context, idOrSlug string, req UpdateTransactionalRequest) (*TransactionalTemplate, error) {
	var resp singleTransactionalResponse
	path := "/transactional/" + url.PathEscape(idOrSlug)
	if err := c.doJSON(ctx, http.MethodPatch, path, req, &resp); err != nil {
		return nil, err
	}
	if resp.Transactional == nil {
		return nil, fmt.Errorf("sequenzy API PATCH %s returned empty transactional template", path)
	}
	return resp.Transactional, nil
}

// DeleteTransactional deletes a transactional template via DELETE /transactional/{idOrSlug}.
func (c *Client) DeleteTransactional(ctx context.Context, idOrSlug string) error {
	path := "/transactional/" + url.PathEscape(idOrSlug)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil)
}
