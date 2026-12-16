package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func newTestClient(t *testing.T, srv *httptest.Server) *client.Client {
	t.Helper()
	c, err := client.NewClient(client.Config{
		APIKey:  "seq_live_test_key",
		BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	return c
}

func makeResourcePlan[T any](t *testing.T, r resource.Resource, model T) tfsdk.Plan {
	t.Helper()
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResp.Diagnostics)
	}

	plan := tfsdk.Plan{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatalf("plan.Set failed: %v", diags)
	}
	return plan
}

func makeResourceState[T any](t *testing.T, r resource.Resource, model T) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResp.Diagnostics)
	}

	state := tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatalf("state.Set failed: %v", diags)
	}
	return state
}

func emptyResourceState(t *testing.T, r resource.Resource) tfsdk.State {
	t.Helper()
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	return tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
}

func makeDataSourceConfig[T any](t *testing.T, d datasource.DataSource, model T) (tfsdk.Config, tfsdk.State) {
	t.Helper()
	ctx := context.Background()
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("datasource schema diagnostics: %v", schemaResp.Diagnostics)
	}

	cfg := tfsdk.Config{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	// Populate config via State then copy Raw so model structs work directly.
	tmpState := tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	if diags := tmpState.Set(ctx, &model); diags.HasError() {
		t.Fatalf("config set failed: %v", diags)
	}
	cfg.Raw = tmpState.Raw

	state := tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	return cfg, state
}

func TestProviderMetadataAndRegistrations(t *testing.T) {
	ctx := context.Background()
	p := New("1.0.0")()

	var metaResp provider.MetadataResponse
	p.Metadata(ctx, provider.MetadataRequest{}, &metaResp)
	if metaResp.TypeName != "sequenzy" {
		t.Fatalf("expected TypeName sequenzy, got %q", metaResp.TypeName)
	}
	if metaResp.Version != "1.0.0" {
		t.Fatalf("expected Version 1.0.0, got %q", metaResp.Version)
	}

	if got := len(p.Resources(ctx)); got != 4 {
		t.Fatalf("expected 4 resources, got %d", got)
	}
	if got := len(p.DataSources(ctx)); got != 4 {
		t.Fatalf("expected 4 data sources, got %d", got)
	}
}

func TestProviderConfigureFromConfigAndEnv(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	p := New("test")()
	var schemaResp provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schemaResp)

	buildCfg := func(m SequenzyProviderModel) tfsdk.Config {
		tmp := tfsdk.State{
			Schema: schemaResp.Schema,
			Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
		}
		if diags := tmp.Set(ctx, &m); diags.HasError() {
			t.Fatalf("set provider model: %v", diags)
		}
		return tfsdk.Config{Schema: schemaResp.Schema, Raw: tmp.Raw}
	}

	// Missing key should fail.
	t.Setenv("SEQUENZY_API_KEY", "")
	t.Setenv("SEQUENZY_BASE_URL", "")
	t.Setenv("SEQUENZY_COMPANY_ID", "")
	var resp provider.ConfigureResponse
	p.Configure(ctx, provider.ConfigureRequest{Config: buildCfg(SequenzyProviderModel{})}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostic when api_key and SEQUENZY_API_KEY are empty")
	}

	// Env var fallback should succeed.
	t.Setenv("SEQUENZY_API_KEY", "seq_live_from_env")
	t.Setenv("SEQUENZY_BASE_URL", srv.URL)
	t.Setenv("SEQUENZY_COMPANY_ID", "cmp_env")
	resp = provider.ConfigureResponse{}
	p.Configure(ctx, provider.ConfigureRequest{Config: buildCfg(SequenzyProviderModel{})}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected error configuring from env: %v", resp.Diagnostics)
	}
	if _, ok := resp.ResourceData.(*client.Client); !ok {
		t.Fatalf("expected *client.Client in ResourceData, got %T", resp.ResourceData)
	}
	if _, ok := resp.DataSourceData.(*client.Client); !ok {
		t.Fatalf("expected *client.Client in DataSourceData, got %T", resp.DataSourceData)
	}

	// Explicit config with invalid base_url should fail cleanly.
	resp = provider.ConfigureResponse{}
	p.Configure(ctx, provider.ConfigureRequest{
		Config: buildCfg(SequenzyProviderModel{
			APIKey:  types.StringValue("seq_live_explicit"),
			BaseURL: types.StringValue("not-a-valid-url"),
		}),
	}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("expected error diagnostic for invalid base_url")
	}
}
