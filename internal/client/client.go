package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production Sequenzy API v1 base URL.
	DefaultBaseURL = "https://api.sequenzy.com/api/v1"
	// DefaultTimeout is the default HTTP request timeout.
	DefaultTimeout = 30 * time.Second
	// maxResponseBodyBytes caps response reads to guard against runaway payloads.
	maxResponseBodyBytes = 10 << 20 // 10 MiB
)

// ErrNotFound is returned (wrapped inside *APIError) when a resource cannot be found (HTTP 404).
var ErrNotFound = errors.New("sequenzy: resource not found")

// Config holds configuration for constructing a Sequenzy API client.
type Config struct {
	APIKey     string
	BaseURL    string
	CompanyID  string
	UserAgent  string
	Timeout    time.Duration
	HTTPClient *http.Client
}

// APIError represents an unsuccessful response from the Sequenzy API.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Message    string
	Code       string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("sequenzy API %s %s failed (HTTP %d, code %s): %s", e.Method, e.Path, e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("sequenzy API %s %s failed (HTTP %d): %s", e.Method, e.Path, e.StatusCode, e.Message)
}

func (e *APIError) Unwrap() error {
	if e.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	return nil
}

// IsNotFound reports whether err represents a 404 Not Found error from Sequenzy.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// Client communicates with the Sequenzy v1 REST API.
type Client struct {
	baseURL    string
	apiKey     string
	companyID  string
	userAgent  string
	httpClient *http.Client
}

// NewClient constructs a configured Sequenzy API client.
// Redirects are blocked so Authorization Bearer credentials can never leak across hosts.
func NewClient(cfg Config) (*Client, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, errors.New("sequenzy API key is required")
	}

	rawBaseURL := strings.TrimSpace(cfg.BaseURL)
	if rawBaseURL == "" {
		rawBaseURL = DefaultBaseURL
	}
	rawBaseURL = strings.TrimRight(rawBaseURL, "/")

	parsed, err := url.Parse(rawBaseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("invalid base_url %q: must be an http or https URL", rawBaseURL)
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	var httpClient *http.Client
	if cfg.HTTPClient != nil {
		// Copy the provided client so we always enforce redirect blocking without mutating the caller's instance.
		cloned := *cfg.HTTPClient
		if cloned.Timeout <= 0 {
			cloned.Timeout = timeout
		}
		cloned.CheckRedirect = blockRedirects
		httpClient = &cloned
	} else {
		httpClient = &http.Client{
			Timeout:       timeout,
			CheckRedirect: blockRedirects,
		}
	}

	userAgent := strings.TrimSpace(cfg.UserAgent)
	if userAgent == "" {
		userAgent = "terraform-provider-sequenzy"
	}

	return &Client{
		baseURL:    rawBaseURL,
		apiKey:     apiKey,
		companyID:  strings.TrimSpace(cfg.CompanyID),
		userAgent:  userAgent,
		httpClient: httpClient,
	}, nil
}

// blockRedirects prevents net/http from following 3xx redirects so Bearer tokens
// are never forwarded to another endpoint or host.
func blockRedirects(_ *http.Request, _ []*http.Request) error {
	return http.ErrUseLastResponse
}

type apiErrorEnvelope struct {
	Success *bool  `json:"success,omitempty"`
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
}

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody any, respOut any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		encoded, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("marshal request body for %s %s: %w", method, path, err)
		}
		bodyReader = bytes.NewReader(encoded)
	}

	fullURL := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return fmt.Errorf("create request %s %s: %w", method, path, err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.companyID != "" {
		req.Header.Set("x-company-id", c.companyID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute %s %s: %w", method, path, err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return fmt.Errorf("read response body for %s %s: %w", method, path, err)
	}

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return &APIError{
			StatusCode: resp.StatusCode,
			Method:     method,
			Path:       path,
			Message:    fmt.Sprintf("unexpected redirect to %q (redirects are blocked to protect credentials)", resp.Header.Get("Location")),
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			Method:     method,
			Path:       path,
		}
		var env apiErrorEnvelope
		if len(bodyBytes) > 0 && json.Unmarshal(bodyBytes, &env) == nil {
			apiErr.Code = env.Code
			switch {
			case env.Error != "":
				apiErr.Message = env.Error
			case env.Message != "":
				apiErr.Message = env.Message
			}
		}
		if apiErr.Message == "" {
			trimmed := strings.TrimSpace(string(bodyBytes))
			if trimmed != "" {
				apiErr.Message = trimmed
			} else {
				apiErr.Message = http.StatusText(resp.StatusCode)
			}
		}
		return apiErr
	}

	if respOut == nil || len(bodyBytes) == 0 {
		return nil
	}

	if err := json.Unmarshal(bodyBytes, respOut); err != nil {
		return fmt.Errorf("decode response for %s %s: %w", method, path, err)
	}

	return nil
}
