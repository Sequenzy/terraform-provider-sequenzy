package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestWebhookResourceCRUDDisabledCreateAndSecretPreservation(t *testing.T) {
	ctx := context.Background()

	type mockWebhook struct {
		ID        string   `json:"id"`
		Name      string   `json:"name"`
		URL       string   `json:"url"`
		Status    string   `json:"status"`
		Events    []string `json:"events"`
		CreatedAt string   `json:"createdAt"`
		UpdatedAt string   `json:"updatedAt"`
	}

	var mu sync.Mutex
	store := map[string]*mockWebhook{}
	nextID := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/webhooks":
			var body struct {
				Name   string   `json:"name"`
				URL    string   `json:"url"`
				Events []string `json:"events"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			nextID++
			id := "whk_" + string(rune('0'+nextID))
			events := body.Events
			if len(events) == 0 {
				events = []string{"email.sent", "email.delivered"}
			}
			item := &mockWebhook{
				ID:        id,
				Name:      body.Name,
				URL:       body.URL,
				Status:    "enabled",
				Events:    events,
				CreatedAt: "2026-04-01T10:00:00.000Z",
				UpdatedAt: "2026-04-01T10:00:00.000Z",
			}
			store[id] = item
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"webhook": map[string]any{
					"id":            item.ID,
					"name":          item.Name,
					"url":           item.URL,
					"status":        item.Status,
					"events":        item.Events,
					"signingSecret": "whsec_only_returned_once_" + id,
					"createdAt":     item.CreatedAt,
					"updatedAt":     item.UpdatedAt,
				},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/webhooks":
			items := make([]*mockWebhook, 0, len(store))
			for _, v := range store {
				items = append(items, v)
			}
			// Notice: GET /webhooks never includes signingSecret.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success":  true,
				"webhooks": items,
			})

		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/webhooks/"):
			id := strings.TrimPrefix(r.URL.Path, "/webhooks/")
			item, ok := store[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"Webhook not found"}`))
				return
			}
			var body struct {
				Name   *string   `json:"name"`
				URL    *string   `json:"url"`
				Events *[]string `json:"events"`
				Status *string   `json:"status"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Name != nil {
				item.Name = *body.Name
			}
			if body.URL != nil {
				item.URL = *body.URL
			}
			if body.Events != nil {
				item.Events = *body.Events
			}
			if body.Status != nil {
				item.Status = *body.Status
			}
			item.UpdatedAt = "2026-04-02T10:00:00.000Z"
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"webhook": item,
			})

		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/webhooks/"):
			id := strings.TrimPrefix(r.URL.Path, "/webhooks/")
			item, ok := store[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"Webhook not found"}`))
				return
			}
			delete(store, id)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "webhook": item})

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	r := NewWebhookResource().(*WebhookResource)
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: newTestClient(t, srv)}, &resource.ConfigureResponse{})

	// 1. Create with status = "disabled" (verifies POST + follow-up PATCH AND secret capture)
	eventsSet, _ := types.SetValueFrom(ctx, types.StringType, []string{"email.bounced", "email.complained"})
	createResp := resource.CreateResponse{State: emptyResourceState(t, r)}
	r.Create(ctx, resource.CreateRequest{
		Plan: makeResourcePlan(t, r, WebhookResourceModel{
			Name:   types.StringValue("Bounce Handler"),
			URL:    types.StringValue("https://hooks.example.com/sequenzy"),
			Events: eventsSet,
			Status: types.StringValue("disabled"),
		}),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", createResp.Diagnostics)
	}

	var state WebhookResourceModel
	createResp.State.Get(ctx, &state)
	if state.ID.ValueString() != "whk_1" {
		t.Fatalf("expected ID whk_1, got %q", state.ID.ValueString())
	}
	if state.Status.ValueString() != "disabled" {
		t.Fatalf("expected status disabled after Create, got %q", state.Status.ValueString())
	}
	if state.SigningSecret.ValueString() != "whsec_only_returned_once_whk_1" {
		t.Fatalf("expected signing_secret preserved after disabled follow-up PATCH, got %q", state.SigningSecret.ValueString())
	}

	// 2. Read (GET /webhooks omits signingSecret -> Terraform state must preserve it)
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", readResp.Diagnostics)
	}
	readResp.State.Get(ctx, &state)
	if state.SigningSecret.ValueString() != "whsec_only_returned_once_whk_1" {
		t.Fatalf("expected signing_secret preserved on Read, got %q", state.SigningSecret.ValueString())
	}

	// 3. Update (re-enable + update URL and events; signing_secret still preserved)
	updatedEvents, _ := types.SetValueFrom(ctx, types.StringType, []string{"email.delivered", "subscriber.created"})
	updateResp := resource.UpdateResponse{State: readResp.State}
	r.Update(ctx, resource.UpdateRequest{
		State: readResp.State,
		Plan: makeResourcePlan(t, r, WebhookResourceModel{
			ID:            state.ID,
			Name:          types.StringValue("Primary Delivery Hook"),
			URL:           types.StringValue("https://hooks.example.com/v2/sequenzy"),
			Events:        updatedEvents,
			Status:        types.StringValue("enabled"),
			SigningSecret: state.SigningSecret,
			CreatedAt:     state.CreatedAt,
		}),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", updateResp.Diagnostics)
	}
	updateResp.State.Get(ctx, &state)
	if state.Status.ValueString() != "enabled" || state.Name.ValueString() != "Primary Delivery Hook" {
		t.Fatalf("unexpected state after Update: %+v", state)
	}
	if state.SigningSecret.ValueString() != "whsec_only_returned_once_whk_1" {
		t.Fatalf("expected signing_secret preserved on Update, got %q", state.SigningSecret.ValueString())
	}

	// 4. Delete
	delResp := resource.DeleteResponse{State: updateResp.State}
	r.Delete(ctx, resource.DeleteRequest{State: updateResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics: %v", delResp.Diagnostics)
	}

	// 5. 404 Drift detection
	driftResp := resource.ReadResponse{State: updateResp.State}
	r.Read(ctx, resource.ReadRequest{State: updateResp.State}, &driftResp)
	if driftResp.Diagnostics.HasError() {
		t.Fatalf("expected clean 404 drift, got: %v", driftResp.Diagnostics)
	}
	if !driftResp.State.Raw.IsNull() {
		t.Fatal("expected webhook removed from state on 404 drift")
	}
}
