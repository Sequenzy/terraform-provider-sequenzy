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

func TestListResourceCRUDAndDrift(t *testing.T) {
	ctx := context.Background()

	type mockList struct {
		ID                     string  `json:"id"`
		Name                   string  `json:"name"`
		Description            *string `json:"description"`
		IsPrivate              bool    `json:"isPrivate"`
		AllowMemberUnsubscribe bool    `json:"allowMemberUnsubscribe"`
		UnsubscribeListOnly    bool    `json:"unsubscribeListOnly"`
		CreatedAt              string  `json:"createdAt"`
	}

	var mu sync.Mutex
	store := map[string]*mockList{}
	var lastPatchBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer seq_live_test_key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"error":"Unauthorized"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/lists":
			var body struct {
				Name                   string  `json:"name"`
				Description            *string `json:"description"`
				IsPrivate              bool    `json:"isPrivate"`
				AllowMemberUnsubscribe bool    `json:"allowMemberUnsubscribe"`
				UnsubscribeListOnly    bool    `json:"unsubscribeListOnly"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			item := &mockList{
				ID:                     "lst_101",
				Name:                   body.Name,
				Description:            body.Description,
				IsPrivate:              body.IsPrivate,
				AllowMemberUnsubscribe: body.AllowMemberUnsubscribe,
				UnsubscribeListOnly:    body.UnsubscribeListOnly,
				CreatedAt:              "2026-04-01T12:00:00.000Z",
			}
			store[item.ID] = item
			// POST /lists omits createdAt just like live createList().
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"list": map[string]any{
					"id":                     item.ID,
					"name":                   item.Name,
					"description":            item.Description,
					"isPrivate":              item.IsPrivate,
					"allowMemberUnsubscribe": item.AllowMemberUnsubscribe,
					"unsubscribeListOnly":    item.UnsubscribeListOnly,
				},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/lists":
			items := make([]*mockList, 0, len(store))
			for _, v := range store {
				items = append(items, v)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"lists":   items,
			})

		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/lists/"):
			id := strings.TrimPrefix(r.URL.Path, "/lists/")
			item, ok := store[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"List not found"}`))
				return
			}
			lastPatchBody = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&lastPatchBody)
			if v, ok := lastPatchBody["name"].(string); ok {
				item.Name = v
			}
			if rawDesc, exists := lastPatchBody["description"]; exists {
				if rawDesc == nil {
					item.Description = nil
				} else if s, ok := rawDesc.(string); ok {
					item.Description = &s
				}
			}
			if v, ok := lastPatchBody["isPrivate"].(bool); ok {
				item.IsPrivate = v
			}
			if v, ok := lastPatchBody["allowMemberUnsubscribe"].(bool); ok {
				item.AllowMemberUnsubscribe = v
			}
			if v, ok := lastPatchBody["unsubscribeListOnly"].(bool); ok {
				item.UnsubscribeListOnly = v
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"list":    item,
			})

		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/lists/"):
			id := strings.TrimPrefix(r.URL.Path, "/lists/")
			if _, ok := store[id]; !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"success":false,"error":"List not found"}`))
				return
			}
			delete(store, id)
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "removedMemberships": 0})

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	r := NewListResource().(*ListResource)
	var cfgResp resource.ConfigureResponse
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: newTestClient(t, srv)}, &cfgResp)
	if cfgResp.Diagnostics.HasError() {
		t.Fatalf("Configure failed: %v", cfgResp.Diagnostics)
	}

	// 1. Create
	createPlan := makeResourcePlan(t, r, ListResourceModel{
		Name:                   types.StringValue("Newsletter"),
		Description:            types.StringValue("Weekly updates"),
		IsPrivate:              types.BoolValue(true),
		AllowMemberUnsubscribe: types.BoolValue(true),
		UnsubscribeListOnly:    types.BoolValue(false),
	})
	createResp := resource.CreateResponse{State: emptyResourceState(t, r)}
	r.Create(ctx, resource.CreateRequest{Plan: createPlan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", createResp.Diagnostics)
	}

	var stateModel ListResourceModel
	createResp.State.Get(ctx, &stateModel)
	if stateModel.ID.ValueString() != "lst_101" || stateModel.Name.ValueString() != "Newsletter" || !stateModel.IsPrivate.ValueBool() {
		t.Fatalf("unexpected state after Create: %+v", stateModel)
	}

	// 2. Read
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", readResp.Diagnostics)
	}
	readResp.State.Get(ctx, &stateModel)
	if stateModel.CreatedAt.ValueString() != "2026-04-01T12:00:00.000Z" {
		t.Fatalf("expected created_at populated on Read, got %q", stateModel.CreatedAt.ValueString())
	}

	// 3. Update (rename + clear description to null + toggle flags)
	updatePlan := makeResourcePlan(t, r, ListResourceModel{
		ID:                     types.StringValue("lst_101"),
		Name:                   types.StringValue("Product Changelog"),
		Description:            types.StringNull(),
		IsPrivate:              types.BoolValue(false),
		AllowMemberUnsubscribe: types.BoolValue(false),
		UnsubscribeListOnly:    types.BoolValue(true),
		CreatedAt:              stateModel.CreatedAt,
	})
	updateResp := resource.UpdateResponse{State: readResp.State}
	r.Update(ctx, resource.UpdateRequest{Plan: updatePlan, State: readResp.State}, &updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", updateResp.Diagnostics)
	}
	updateResp.State.Get(ctx, &stateModel)
	if stateModel.Name.ValueString() != "Product Changelog" || !stateModel.Description.IsNull() || !stateModel.UnsubscribeListOnly.ValueBool() {
		t.Fatalf("unexpected state after Update: %+v", stateModel)
	}
	if rawDesc, exists := lastPatchBody["description"]; !exists || rawDesc != nil {
		t.Fatalf("expected explicit description:null in PATCH payload, got %#v", lastPatchBody)
	}

	// 4. Delete
	delResp := resource.DeleteResponse{State: updateResp.State}
	r.Delete(ctx, resource.DeleteRequest{State: updateResp.State}, &delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics: %v", delResp.Diagnostics)
	}

	// 5. Idempotent Delete on already-deleted resource (404 ignored)
	delAgainResp := resource.DeleteResponse{State: updateResp.State}
	r.Delete(ctx, resource.DeleteRequest{State: updateResp.State}, &delAgainResp)
	if delAgainResp.Diagnostics.HasError() {
		t.Fatalf("expected 404 delete to be ignored, got diagnostics: %v", delAgainResp.Diagnostics)
	}

	// 6. 404 Drift detection on Read
	driftResp := resource.ReadResponse{State: updateResp.State}
	r.Read(ctx, resource.ReadRequest{State: updateResp.State}, &driftResp)
	if driftResp.Diagnostics.HasError() {
		t.Fatalf("expected no error on 404 drift, got: %v", driftResp.Diagnostics)
	}
	if !driftResp.State.Raw.IsNull() {
		t.Fatal("expected resource to be removed from state on 404 drift")
	}

	// 7. ImportState
	importResp := resource.ImportStateResponse{State: emptyResourceState(t, r)}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "lst_imported"}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState failed: %v", importResp.Diagnostics)
	}
	importResp.State.Get(ctx, &stateModel)
	if stateModel.ID.ValueString() != "lst_imported" {
		t.Fatalf("expected imported ID lst_imported, got %q", stateModel.ID.ValueString())
	}
}

func TestListResourceErrorHandling(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"success":false,"error":"database unavailable"}`))
	}))
	defer srv.Close()

	r := NewListResource().(*ListResource)
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: newTestClient(t, srv)}, &resource.ConfigureResponse{})

	createResp := resource.CreateResponse{State: emptyResourceState(t, r)}
	r.Create(ctx, resource.CreateRequest{
		Plan: makeResourcePlan(t, r, ListResourceModel{
			Name:                   types.StringValue("Fail"),
			IsPrivate:              types.BoolValue(false),
			AllowMemberUnsubscribe: types.BoolValue(false),
			UnsubscribeListOnly:    types.BoolValue(false),
		}),
	}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostic on HTTP 500")
	}
}
