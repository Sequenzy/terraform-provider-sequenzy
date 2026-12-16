package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// AvailableTagColors lists the canonical tag colors accepted by the Sequenzy API.
var AvailableTagColors = []string{
	"gray",
	"red",
	"orange",
	"amber",
	"yellow",
	"lime",
	"green",
	"emerald",
	"teal",
	"cyan",
	"sky",
	"blue",
	"indigo",
	"violet",
	"purple",
	"fuchsia",
	"pink",
	"rose",
}

// Tag represents a Sequenzy tag definition returned by /tags endpoints.
type Tag struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	IsSystem bool   `json:"isSystem"`
}

// CreateTagRequest is the request payload for POST /tags.
type CreateTagRequest struct {
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// UpdateTagRequest is the request payload for PATCH /tags/{tagId}.
type UpdateTagRequest struct {
	Name  *string `json:"name,omitempty"`
	Color *string `json:"color,omitempty"`
}

type listTagsResponse struct {
	Success bool  `json:"success"`
	Tags    []Tag `json:"tags"`
}

type singleTagResponse struct {
	Success bool   `json:"success"`
	Tag     *Tag   `json:"tag"`
	Status  string `json:"status,omitempty"`
}

// ListTags retrieves all tags in the workspace via GET /tags.
func (c *Client) ListTags(ctx context.Context) ([]Tag, error) {
	var resp listTagsResponse
	if err := c.doJSON(ctx, http.MethodGet, "/tags", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Tags, nil
}

// GetTag retrieves a single tag by ID using GET /tags (no single-item GET endpoint exists).
// Returns an *APIError with status 404 (matching IsNotFound) when the tag does not exist.
func (c *Client) GetTag(ctx context.Context, id string) (*Tag, error) {
	items, err := c.ListTags(ctx)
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
		Path:       "/tags",
		Message:    fmt.Sprintf("Tag %q not found", id),
	}
}

// CreateTag creates a new tag via POST /tags.
func (c *Client) CreateTag(ctx context.Context, req CreateTagRequest) (*Tag, error) {
	var resp singleTagResponse
	if err := c.doJSON(ctx, http.MethodPost, "/tags", req, &resp); err != nil {
		return nil, err
	}
	if resp.Tag == nil {
		return nil, fmt.Errorf("sequenzy API POST /tags returned empty tag")
	}
	return resp.Tag, nil
}

// UpdateTag updates an existing tag via PATCH /tags/{tagId}.
func (c *Client) UpdateTag(ctx context.Context, id string, req UpdateTagRequest) (*Tag, error) {
	var resp singleTagResponse
	path := "/tags/" + url.PathEscape(id)
	if err := c.doJSON(ctx, http.MethodPatch, path, req, &resp); err != nil {
		return nil, err
	}
	if resp.Tag == nil {
		return nil, fmt.Errorf("sequenzy API PATCH %s returned empty tag", path)
	}
	return resp.Tag, nil
}

// DeleteTag deletes a tag via DELETE /tags/{tagId}.
func (c *Client) DeleteTag(ctx context.Context, id string) error {
	path := "/tags/" + url.PathEscape(id)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil)
}
