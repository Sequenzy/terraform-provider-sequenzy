package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// List represents a Sequenzy subscriber list returned by /lists endpoints.
type List struct {
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	Description            *string `json:"description"`
	IsPrivate              bool    `json:"isPrivate"`
	AllowMemberUnsubscribe bool    `json:"allowMemberUnsubscribe"`
	UnsubscribeListOnly    bool    `json:"unsubscribeListOnly"`
	CreatedAt              string  `json:"createdAt"`
	SubscriberCount        int64   `json:"subscriberCount"`
	ActiveSubscriberCount  int64   `json:"activeSubscriberCount"`
}

// CreateListRequest is the request payload for POST /lists.
type CreateListRequest struct {
	Name                   string  `json:"name"`
	Description            *string `json:"description,omitempty"`
	IsPrivate              *bool   `json:"isPrivate,omitempty"`
	AllowMemberUnsubscribe *bool   `json:"allowMemberUnsubscribe,omitempty"`
	UnsubscribeListOnly    *bool   `json:"unsubscribeListOnly,omitempty"`
}

// UpdateListRequest is the request payload for PATCH /lists/{listId}.
// DescriptionSet distinguishes omitting description from explicitly setting it to null.
type UpdateListRequest struct {
	Name                   *string
	DescriptionSet         bool
	Description            *string
	IsPrivate              *bool
	AllowMemberUnsubscribe *bool
	UnsubscribeListOnly    *bool
}

// MarshalJSON encodes only the fields requested for update, preserving explicit null for description.
func (r UpdateListRequest) MarshalJSON() ([]byte, error) {
	payload := make(map[string]any)
	if r.Name != nil {
		payload["name"] = *r.Name
	}
	if r.DescriptionSet {
		payload["description"] = r.Description
	}
	if r.IsPrivate != nil {
		payload["isPrivate"] = *r.IsPrivate
	}
	if r.AllowMemberUnsubscribe != nil {
		payload["allowMemberUnsubscribe"] = *r.AllowMemberUnsubscribe
	}
	if r.UnsubscribeListOnly != nil {
		payload["unsubscribeListOnly"] = *r.UnsubscribeListOnly
	}
	return json.Marshal(payload)
}

type listListsResponse struct {
	Success bool   `json:"success"`
	Lists   []List `json:"lists"`
}

type singleListResponse struct {
	Success bool  `json:"success"`
	List    *List `json:"list"`
}

// ListLists retrieves all lists in the workspace via GET /lists.
func (c *Client) ListLists(ctx context.Context) ([]List, error) {
	var resp listListsResponse
	if err := c.doJSON(ctx, http.MethodGet, "/lists", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Lists, nil
}

// GetList retrieves a single list by ID using GET /lists (no single-item GET endpoint exists).
// Returns an *APIError with status 404 (matching IsNotFound) when the list does not exist.
func (c *Client) GetList(ctx context.Context, id string) (*List, error) {
	items, err := c.ListLists(ctx)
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
		Path:       "/lists",
		Message:    fmt.Sprintf("List %q not found", id),
	}
}

// CreateList creates a new list via POST /lists.
func (c *Client) CreateList(ctx context.Context, req CreateListRequest) (*List, error) {
	var resp singleListResponse
	if err := c.doJSON(ctx, http.MethodPost, "/lists", req, &resp); err != nil {
		return nil, err
	}
	if resp.List == nil {
		return nil, fmt.Errorf("sequenzy API POST /lists returned empty list")
	}
	return resp.List, nil
}

// UpdateList updates an existing list via PATCH /lists/{listId}.
func (c *Client) UpdateList(ctx context.Context, id string, req UpdateListRequest) (*List, error) {
	var resp singleListResponse
	path := "/lists/" + url.PathEscape(id)
	if err := c.doJSON(ctx, http.MethodPatch, path, req, &resp); err != nil {
		return nil, err
	}
	if resp.List == nil {
		return nil, fmt.Errorf("sequenzy API PATCH %s returned empty list", path)
	}
	return resp.List, nil
}

// DeleteList deletes a list via DELETE /lists/{listId}.
func (c *Client) DeleteList(ctx context.Context, id string) error {
	path := "/lists/" + url.PathEscape(id)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil)
}
