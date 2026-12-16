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

func TestTagResourceCRUDAndDrift(t *testing.T) {
	ctx := context.Background()

	type mockTag struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Color    string `json:"color"`
		IsSystem bool   `json:"isSystem"`
	}

	var mu sync.Mutex
	store := map[string]*mockTag{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/tags":
			var body struct {
				Name  string `json:"name"`
				Color string `json:"color"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			color := body.Color
			if color == "" {
				color = "gray"
			}
			item := &mockTag{
				ID:       "tag_1",
				Name:     strings.ToLower(strings.ReplaceAll(body.Name, " ", "-")),
				Color:    color,
				IsSystem: false,
			}
			store[item.ID] = item
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "tag": item})

		case r.Method == http.MethodGet && r.URL.Path == "/tags":
			items := make([]*mockTag, 0, len(store))
			for _, v := range store {
				items = append(items, v)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "tags": items})

		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/tags/"):
			id := strings.TrimPrefix(r.URL.Path, "/tags/")
			item, ok := store[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"Tag not found"}`))
				return
			}
			var body struct {
				Name  *string `json:"name"`
				Color *string `json:"color"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Name == nil && body.Color == nil {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"success":false,"error":"Provide a name or a color to update"}`))
				return
			}
			if body.Name != nil {
				item.Name = *body.Name
				// Simulate 202 Accepted for background rename propagation.
				w.WriteHeader(http.StatusAccepted)
			}
			if body.Color != nil {
				item.Color = *body.Color
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "tag": item, "status": "processing"})

		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/tags/"):
			id := strings.TrimPrefix(r.URL.Path, "/tags/")
			if _, ok := store[id]; !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"Tag not found"}`))
				return
			}
			delete(store, id)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	r := NewTagResource().(*TagResource)
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: newTestClient(t, srv)}, &resource.ConfigureResponse{})

	// Create
	createResp := resource.CreateResponse{State: emptyResourceState(t, r)}
	r.Create(ctx, resource.CreateRequest{
		Plan: makeResourcePlan(t, r, TagResourceModel{
			Name:  types.StringValue("beta-user"),
			Color: types.StringValue("indigo"),
		}),
	}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", createResp.Diagnostics)
	}

	var state TagResourceModel
	createResp.State.Get(ctx, &state)
	if state.ID.ValueString() != "tag_1" || state.Color.ValueString() != "indigo" {
		t.Fatalf("unexpected tag state after Create: %+v", state)
	}

	// Read
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", readResp.Diagnostics)
	}

	// Update (rename + recolor with HTTP 202)
	updateResp := resource.UpdateResponse{State: readResp.State}
	r.Update(ctx, resource.UpdateRequest{
		State: readResp.State,
		Plan: makeResourcePlan(t, r, TagResourceModel{
			ID:    types.StringValue("tag_1"),
			Name:  types.StringValue("pro-user"),
			Color: types.StringValue("emerald"),
		}),
	}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", updateResp.Diagnostics)
	}
	updateResp.State.Get(ctx, &state)
	if state.Name.ValueString() != "pro-user" || state.Color.ValueString() != "emerald" {
		t.Fatalf("unexpected tag state after Update: %+v", state)
	}

	// Delete
	delResp := resource.DeleteResponse{State: updateResp.State}
	r.Delete(ctx, resource.DeleteRequest{State: updateResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics: %v", delResp.Diagnostics)
	}

	// Drift detection
	driftResp := resource.ReadResponse{State: updateResp.State}
	r.Read(ctx, resource.ReadRequest{State: updateResp.State}, &driftResp)
	if driftResp.Diagnostics.HasError() {
		t.Fatalf("expected clean 404 drift, got: %v", driftResp.Diagnostics)
	}
	if !driftResp.State.Raw.IsNull() {
		t.Fatal("expected tag removed from state on 404 drift")
	}
}

func TestTagResourceConflictError(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"success":false,"error":"A tag with this name already exists"}`))
	}))
	defer srv.Close()

	r := NewTagResource().(*TagResource)
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: newTestClient(t, srv)}, &resource.ConfigureResponse{})

	createResp := resource.CreateResponse{State: emptyResourceState(t, r)}
	r.Create(ctx, resource.CreateRequest{
		Plan: makeResourcePlan(t, r, TagResourceModel{
			Name:  types.StringValue("duplicate"),
			Color: types.StringValue("gray"),
		}),
	}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostic on HTTP 409 conflict")
	}
}
