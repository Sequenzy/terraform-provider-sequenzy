package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTransactionalTemplateResourceCRUDAndDrift(t *testing.T) {
	ctx := context.Background()

	var mu sync.Mutex
	store := map[string]*client.TransactionalTemplate{}
	var lastPatch map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/transactional":
			var body struct {
				Name        string   `json:"name"`
				Slug        string   `json:"slug"`
				Subject     string   `json:"subject"`
				PreviewText *string  `json:"previewText"`
				HTML        string   `json:"html"`
				Enabled     *bool    `json:"enabled"`
				Labels      []string `json:"labels"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			slug := body.Slug
			if slug == "" {
				slug = strings.ToLower(strings.ReplaceAll(body.Name, " ", "-"))
			}
			enabled := true
			if body.Enabled != nil {
				enabled = *body.Enabled
			}
			subj := body.Subject
			item := &client.TransactionalTemplate{
				ID:          "tx_1",
				Name:        body.Name,
				Slug:        slug,
				EmailID:     "em_1",
				Labels:      body.Labels,
				Subject:     &subj,
				PreviewText: body.PreviewText,
				Blocks: []client.EmailBlock{
					{ID: "blk_1", Type: "text", Variant: "html", Content: body.HTML},
				},
				Enabled:   enabled,
				ManagedBy: "template",
				Variables: []string{"firstName"},
				CreatedAt: "2026-04-01T08:00:00.000Z",
				UpdatedAt: "2026-04-01T08:00:00.000Z",
			}
			store[item.ID] = item
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "transactional": item})

		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/transactional/"):
			id := strings.TrimPrefix(r.URL.Path, "/transactional/")
			item, ok := store[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"Transactional email not found"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "transactional": item})

		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/transactional/"):
			id := strings.TrimPrefix(r.URL.Path, "/transactional/")
			item, ok := store[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"Transactional email not found"}`))
				return
			}
			lastPatch = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&lastPatch)
			if v, ok := lastPatch["name"].(string); ok {
				item.Name = v
			}
			if v, ok := lastPatch["subject"].(string); ok {
				s := v
				item.Subject = &s
			}
			if rawPT, exists := lastPatch["previewText"]; exists {
				if rawPT == nil {
					item.PreviewText = nil
				} else if s, ok := rawPT.(string); ok {
					item.PreviewText = &s
				}
			}
			if v, ok := lastPatch["html"].(string); ok {
				item.Blocks = []client.EmailBlock{{ID: "blk_2", Type: "text", Variant: "html", Content: v}}
			}
			if v, ok := lastPatch["enabled"].(bool); ok {
				item.Enabled = v
			}
			if rawLabels, exists := lastPatch["labels"]; exists {
				arr, _ := rawLabels.([]any)
				labels := make([]string, 0, len(arr))
				for _, entry := range arr {
					if s, ok := entry.(string); ok {
						labels = append(labels, s)
					}
				}
				item.Labels = labels
			}
			item.UpdatedAt = "2026-04-02T08:00:00.000Z"
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "transactional": item})

		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/transactional/"):
			id := strings.TrimPrefix(r.URL.Path, "/transactional/")
			if _, ok := store[id]; !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"Transactional email not found"}`))
				return
			}
			delete(store, id)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "message": "Transactional email deleted"})

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	r := NewTransactionalTemplateResource().(*TransactionalTemplateResource)
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: newTestClient(t, srv)}, &resource.ConfigureResponse{})

	labelsSet, _ := types.SetValueFrom(ctx, types.StringType, []string{"auth"})

	// Create
	createResp := resource.CreateResponse{State: emptyResourceState(t, r)}
	r.Create(ctx, resource.CreateRequest{
		Plan: makeResourcePlan(t, r, TransactionalTemplateResourceModel{
			Name:        types.StringValue("Password Reset"),
			Slug:        types.StringValue("password-reset"),
			Subject:     types.StringValue("Reset your password, {{firstName}}"),
			PreviewText: types.StringValue("Valid for 30 minutes"),
			HTML:        types.StringValue("<p>Hi {{firstName}}, reset here.</p>"),
			Enabled:     types.BoolValue(true),
			Labels:      labelsSet,
			Variables:   types.ListUnknown(types.StringType),
		}),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", createResp.Diagnostics)
	}

	var state TransactionalTemplateResourceModel
	createResp.State.Get(ctx, &state)
	if state.ID.ValueString() != "tx_1" || state.Slug.ValueString() != "password-reset" || state.HTML.ValueString() != "<p>Hi {{firstName}}, reset here.</p>" {
		t.Fatalf("unexpected state after Create: %+v", state)
	}

	// Read (verifies raw HTML block round-trip)
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", readResp.Diagnostics)
	}
	readResp.State.Get(ctx, &state)
	if state.HTML.ValueString() != "<p>Hi {{firstName}}, reset here.</p>" {
		t.Fatalf("expected raw HTML round-trip, got %q", state.HTML.ValueString())
	}

	// Update (clear preview_text to null, disable template, update HTML)
	emptyLabels, _ := types.SetValueFrom(ctx, types.StringType, []string{})
	updateResp := resource.UpdateResponse{State: readResp.State}
	r.Update(ctx, resource.UpdateRequest{
		State: readResp.State,
		Plan: makeResourcePlan(t, r, TransactionalTemplateResourceModel{
			ID:          state.ID,
			Name:        types.StringValue("Password Reset v2"),
			Slug:        state.Slug,
			Subject:     types.StringValue("Updated reset link"),
			PreviewText: types.StringNull(),
			HTML:        types.StringValue("<p>Updated HTML</p>"),
			Enabled:     types.BoolValue(false),
			Labels:      emptyLabels,
			EmailID:     state.EmailID,
			Variables:   types.ListUnknown(types.StringType),
			CreatedAt:   state.CreatedAt,
		}),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", updateResp.Diagnostics)
	}
	updateResp.State.Get(ctx, &state)
	if state.Enabled.ValueBool() || !state.PreviewText.IsNull() || state.HTML.ValueString() != "<p>Updated HTML</p>" {
		t.Fatalf("unexpected state after Update: %+v", state)
	}
	if rawPT, exists := lastPatch["previewText"]; !exists || rawPT != nil {
		t.Fatalf("expected previewText:null in PATCH payload, got %#v", lastPatch)
	}

	// Delete
	delResp := resource.DeleteResponse{State: updateResp.State}
	r.Delete(ctx, resource.DeleteRequest{State: updateResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics: %v", delResp.Diagnostics)
	}

	// 404 Drift detection
	driftResp := resource.ReadResponse{State: updateResp.State}
	r.Read(ctx, resource.ReadRequest{State: updateResp.State}, &driftResp)
	if driftResp.Diagnostics.HasError() {
		t.Fatalf("expected clean 404 drift, got: %v", driftResp.Diagnostics)
	}
	if !driftResp.State.Raw.IsNull() {
		t.Fatal("expected transactional template removed from state on 404 drift")
	}
}
