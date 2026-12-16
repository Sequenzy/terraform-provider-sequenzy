package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDataSourcesRead(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/lists":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"lists": []map[string]any{
					{
						"id":                     "lst_1",
						"name":                   "Main Newsletter",
						"description":            "Subscribers",
						"isPrivate":              false,
						"allowMemberUnsubscribe": true,
						"unsubscribeListOnly":    false,
						"subscriberCount":        120,
						"activeSubscriberCount":  110,
						"createdAt":              "2026-01-01T00:00:00Z",
					},
				},
			})
		case "/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"tags": []map[string]any{
					{"id": "tag_1", "name": "vip", "color": "amber", "isSystem": false},
				},
			})
		case "/templates":
			if r.URL.Query().Get("isTemplate") != "true" {
				t.Errorf("expected isTemplate=true, got %q", r.URL.Query().Get("isTemplate"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"templates": []map[string]any{
					{
						"id":          "tpl_1",
						"name":        "Welcome Email",
						"subject":     "Welcome aboard",
						"previewText": "Get started in 2 minutes",
						"emailPreset": "branded",
						"labels":      []string{"onboarding"},
						"isTemplate":  true,
						"createdAt":   "2026-01-01T00:00:00Z",
						"updatedAt":   "2026-01-02T00:00:00Z",
					},
				},
				"pagination": map[string]any{"limit": 100, "offset": 0, "count": 1, "total": 1, "hasMore": false},
			})
		case "/transactional":
			if r.URL.Query().Get("status") != "active" {
				t.Errorf("expected status=active, got %q", r.URL.Query().Get("status"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"transactional": []map[string]any{
					{
						"id":          "tx_1",
						"name":        "Verify Email",
						"slug":        "verify-email",
						"emailId":     "em_1",
						"subject":     "Verify your address",
						"emailPreset": "branded",
						"enabled":     true,
						"managedBy":   "template",
						"labels":      []string{"auth"},
						"createdAt":   "2026-01-01T00:00:00Z",
						"updatedAt":   "2026-01-02T00:00:00Z",
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	// 1. sequenzy_lists
	listsDS := NewListsDataSource().(*ListsDataSource)
	listsDS.Configure(ctx, datasource.ConfigureRequest{ProviderData: c}, &datasource.ConfigureResponse{})
	listsCfg, listsState := makeDataSourceConfig(t, listsDS, ListsDataSourceModel{})
	listsResp := datasource.ReadResponse{State: listsState}
	listsDS.Read(ctx, datasource.ReadRequest{Config: listsCfg}, &listsResp)
	if listsResp.Diagnostics.HasError() {
		t.Fatalf("ListsDataSource Read error: %v", listsResp.Diagnostics)
	}
	var gotLists ListsDataSourceModel
	listsResp.State.Get(ctx, &gotLists)
	if len(gotLists.Lists) != 1 || gotLists.Lists[0].SubscriberCount.ValueInt64() != 120 {
		t.Fatalf("unexpected lists result: %+v", gotLists)
	}

	// 2. sequenzy_tags
	tagsDS := NewTagsDataSource().(*TagsDataSource)
	tagsDS.Configure(ctx, datasource.ConfigureRequest{ProviderData: c}, &datasource.ConfigureResponse{})
	tagsCfg, tagsState := makeDataSourceConfig(t, tagsDS, TagsDataSourceModel{})
	tagsResp := datasource.ReadResponse{State: tagsState}
	tagsDS.Read(ctx, datasource.ReadRequest{Config: tagsCfg}, &tagsResp)
	if tagsResp.Diagnostics.HasError() {
		t.Fatalf("TagsDataSource Read error: %v", tagsResp.Diagnostics)
	}
	var gotTags TagsDataSourceModel
	tagsResp.State.Get(ctx, &gotTags)
	if len(gotTags.Tags) != 1 || gotTags.Tags[0].Name.ValueString() != "vip" {
		t.Fatalf("unexpected tags result: %+v", gotTags)
	}

	// 3. sequenzy_templates
	tplDS := NewTemplatesDataSource().(*TemplatesDataSource)
	tplDS.Configure(ctx, datasource.ConfigureRequest{ProviderData: c}, &datasource.ConfigureResponse{})
	tplCfg, tplState := makeDataSourceConfig(t, tplDS, TemplatesDataSourceModel{
		IsTemplate: types.BoolValue(true),
		Label:      types.StringValue("onboarding"),
	})
	tplResp := datasource.ReadResponse{State: tplState}
	tplDS.Read(ctx, datasource.ReadRequest{Config: tplCfg}, &tplResp)
	if tplResp.Diagnostics.HasError() {
		t.Fatalf("TemplatesDataSource Read error: %v", tplResp.Diagnostics)
	}
	var gotTpls TemplatesDataSourceModel
	tplResp.State.Get(ctx, &gotTpls)
	if len(gotTpls.Templates) != 1 || gotTpls.Templates[0].ID.ValueString() != "tpl_1" {
		t.Fatalf("unexpected templates result: %+v", gotTpls)
	}

	// 4. sequenzy_transactional_templates
	txDS := NewTransactionalTemplatesDataSource().(*TransactionalTemplatesDataSource)
	txDS.Configure(ctx, datasource.ConfigureRequest{ProviderData: c}, &datasource.ConfigureResponse{})
	txCfg, txState := makeDataSourceConfig(t, txDS, TransactionalTemplatesDataSourceModel{
		Status: types.StringValue("active"),
	})
	txResp := datasource.ReadResponse{State: txState}
	txDS.Read(ctx, datasource.ReadRequest{Config: txCfg}, &txResp)
	if txResp.Diagnostics.HasError() {
		t.Fatalf("TransactionalTemplatesDataSource Read error: %v", txResp.Diagnostics)
	}
	var gotTx TransactionalTemplatesDataSourceModel
	txResp.State.Get(ctx, &gotTx)
	if len(gotTx.Templates) != 1 || gotTx.Templates[0].Slug.ValueString() != "verify-email" {
		t.Fatalf("unexpected transactional templates result: %+v", gotTx)
	}
}

func TestDataSourcesErrorHandling(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"success":false,"error":"Invalid API key"}`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)

	listsDS := NewListsDataSource().(*ListsDataSource)
	listsDS.Configure(ctx, datasource.ConfigureRequest{ProviderData: c}, &datasource.ConfigureResponse{})
	cfg, state := makeDataSourceConfig(t, listsDS, ListsDataSourceModel{})
	resp := datasource.ReadResponse{State: state}
	listsDS.Read(ctx, datasource.ReadRequest{Config: cfg}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostic on 401")
	}
}
