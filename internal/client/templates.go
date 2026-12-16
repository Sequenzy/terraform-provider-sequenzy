package client

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Template represents an email template returned by GET /templates.
type Template struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Subject     string   `json:"subject"`
	PreviewText *string  `json:"previewText"`
	EmailPreset string   `json:"emailPreset"`
	Labels      []string `json:"labels"`
	IsTemplate  bool     `json:"isTemplate"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
}

// ListTemplatesOptions filters GET /templates.
type ListTemplatesOptions struct {
	IsTemplate *bool
	Label      string
}

type templatesPagination struct {
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	Count   int  `json:"count"`
	Total   int  `json:"total"`
	HasMore bool `json:"hasMore"`
}

type listTemplatesResponse struct {
	Success    bool                 `json:"success"`
	Templates  []Template           `json:"templates"`
	Pagination *templatesPagination `json:"pagination,omitempty"`
}

// ListTemplates retrieves email templates via GET /templates, following pagination until exhausted.
func (c *Client) ListTemplates(ctx context.Context, opts ListTemplatesOptions) ([]Template, error) {
	const pageLimit = 100
	const maxPages = 100

	var all []Template
	offset := 0

	for page := 0; page < maxPages; page++ {
		params := url.Values{}
		params.Set("limit", strconv.Itoa(pageLimit))
		params.Set("offset", strconv.Itoa(offset))
		if opts.IsTemplate != nil {
			params.Set("isTemplate", strconv.FormatBool(*opts.IsTemplate))
		}
		if opts.Label != "" {
			params.Set("label", opts.Label)
		}

		path := "/templates?" + params.Encode()
		var resp listTemplatesResponse
		if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
			return nil, err
		}

		all = append(all, resp.Templates...)
		if resp.Pagination == nil || !resp.Pagination.HasMore || len(resp.Templates) == 0 {
			break
		}
		offset += len(resp.Templates)
	}

	return all, nil
}
