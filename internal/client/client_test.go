package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClientValidation(t *testing.T) {
	if _, err := NewClient(Config{}); err == nil {
		t.Fatal("expected error when API key is missing")
	}

	if _, err := NewClient(Config{APIKey: "seq_live_test", BaseURL: "ftp://example.com"}); err == nil {
		t.Fatal("expected error for non-http/https base URL")
	}

	if _, err := NewClient(Config{APIKey: "seq_live_test", BaseURL: "not-a-url"}); err == nil {
		t.Fatal("expected error for malformed base URL")
	}

	c, err := NewClient(Config{APIKey: "seq_live_test", BaseURL: "https://api.sequenzy.com/api/v1/"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != DefaultBaseURL {
		t.Fatalf("expected trimmed baseURL %q, got %q", DefaultBaseURL, c.baseURL)
	}
}

func TestClientAuthHeaders(t *testing.T) {
	var gotAuth, gotCompany, gotUA, gotAccept string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotCompany = r.Header.Get("x-company-id")
		gotUA = r.Header.Get("User-Agent")
		gotAccept = r.Header.Get("Accept")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"lists":[]}`))
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:    "seq_user_secret123",
		BaseURL:   srv.URL,
		CompanyID: "cmp_abc",
		UserAgent: "terraform-provider-sequenzy/1.0.0",
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	if _, err := c.ListLists(context.Background()); err != nil {
		t.Fatalf("ListLists failed: %v", err)
	}

	if gotAuth != "Bearer seq_user_secret123" {
		t.Fatalf("expected Bearer auth header, got %q", gotAuth)
	}
	if gotCompany != "cmp_abc" {
		t.Fatalf("expected x-company-id header cmp_abc, got %q", gotCompany)
	}
	if gotUA != "terraform-provider-sequenzy/1.0.0" {
		t.Fatalf("expected User-Agent terraform-provider-sequenzy/1.0.0, got %q", gotUA)
	}
	if gotAccept != "application/json" {
		t.Fatalf("expected Accept application/json, got %q", gotAccept)
	}
}

func TestClientBlocksRedirects(t *testing.T) {
	var targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	redirecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/steal", http.StatusFound)
	}))
	defer redirecting.Close()

	c, err := NewClient(Config{
		APIKey:  "seq_live_secret",
		BaseURL: redirecting.URL,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	_, err = c.ListLists(context.Background())
	if err == nil {
		t.Fatal("expected error on redirect response")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusFound {
		t.Fatalf("expected HTTP 302 status, got %d", apiErr.StatusCode)
	}
	if targetHits.Load() != 0 {
		t.Fatalf("redirect target received %d hits; expected 0 to prevent Bearer token leakage", targetHits.Load())
	}
}

func TestClientTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:  "seq_live_secret",
		BaseURL: srv.URL,
		Timeout: 40 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	_, err = c.ListLists(context.Background())
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !strings.Contains(err.Error(), "Timeout") && !strings.Contains(err.Error(), "deadline exceeded") {
		t.Fatalf("expected timeout error, got: %v", err)
	}
}

func TestClientErrorDecodingAndNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/transactional/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"success":false,"error":"Transactional email \"missing\" not found"}`))
		case "/tags/conflict":
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"success":false,"error":"A tag with this name already exists","code":"tag_name_taken"}`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`plain text upstream failure`))
		}
	}))
	defer srv.Close()

	c, err := NewClient(Config{APIKey: "seq_live_secret", BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	_, err = c.GetTransactional(context.Background(), "missing")
	if !IsNotFound(err) {
		t.Fatalf("expected IsNotFound(err)=true, got err=%v", err)
	}

	name := "dup"
	_, err = c.UpdateTag(context.Background(), "conflict", UpdateTagRequest{Name: &name})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusConflict || apiErr.Code != "tag_name_taken" {
		t.Fatalf("unexpected conflict error: %#v", err)
	}

	if err := c.DeleteList(context.Background(), "boom"); err == nil || !strings.Contains(err.Error(), "plain text upstream failure") {
		t.Fatalf("expected plain text error body, got %v", err)
	}
}

func TestListTemplatesPagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/templates" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.URL.Query().Get("isTemplate") != "true" {
			t.Fatalf("expected isTemplate=true, got %q", r.URL.Query().Get("isTemplate"))
		}
		if r.URL.Query().Get("label") != "onboarding" {
			t.Fatalf("expected label=onboarding, got %q", r.URL.Query().Get("label"))
		}
		offset := r.URL.Query().Get("offset")
		w.Header().Set("Content-Type", "application/json")
		if offset == "0" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"templates": []map[string]any{
					{"id": "tpl_1", "name": "Welcome 1", "subject": "Hi", "emailPreset": "branded", "labels": []string{"onboarding"}, "isTemplate": true, "createdAt": "2026-01-01T00:00:00Z", "updatedAt": "2026-01-01T00:00:00Z"},
				},
				"pagination": map[string]any{
					"limit": 100, "offset": 0, "count": 1, "total": 2, "hasMore": true,
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"templates": []map[string]any{
				{"id": "tpl_2", "name": "Welcome 2", "subject": "Follow-up", "emailPreset": "plain", "labels": []string{"onboarding"}, "isTemplate": true, "createdAt": "2026-01-02T00:00:00Z", "updatedAt": "2026-01-02T00:00:00Z"},
			},
			"pagination": map[string]any{
				"limit": 100, "offset": 1, "count": 1, "total": 2, "hasMore": false,
			},
		})
	}))
	defer srv.Close()

	c, err := NewClient(Config{APIKey: "seq_live_secret", BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	onlyTemplates := true
	items, err := c.ListTemplates(context.Background(), ListTemplatesOptions{
		IsTemplate: &onlyTemplates,
		Label:      "onboarding",
	})
	if err != nil {
		t.Fatalf("ListTemplates failed: %v", err)
	}
	if len(items) != 2 || items[0].ID != "tpl_1" || items[1].ID != "tpl_2" {
		t.Fatalf("unexpected paginated templates: %+v", items)
	}
}
