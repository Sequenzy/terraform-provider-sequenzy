package provider

import (
	"context"
	"os"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = (*SequenzyProvider)(nil)

// SequenzyProvider defines the Terraform provider implementation for Sequenzy.
type SequenzyProvider struct {
	version string
}

// SequenzyProviderModel describes the provider configuration schema.
type SequenzyProviderModel struct {
	APIKey    types.String `tfsdk:"api_key"`
	BaseURL   types.String `tfsdk:"base_url"`
	CompanyID types.String `tfsdk:"company_id"`
}

// New returns a provider factory function pinned to the given version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &SequenzyProvider{
			version: version,
		}
	}
}

func (p *SequenzyProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "sequenzy"
	resp.Version = p.version
}

func (p *SequenzyProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Sequenzy email marketing and transactional messaging resources (lists, tags, outbound webhooks, and transactional email templates) via the Sequenzy v1 API.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "Sequenzy API key (`seq_live_...` or `seq_user_...`), sent as `Authorization: Bearer <api_key>`. Can also be set via the `SEQUENZY_API_KEY` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Base URL for the Sequenzy API v1. Defaults to `https://api.sequenzy.com/api/v1`. Can also be set via the `SEQUENZY_BASE_URL` environment variable.",
				Optional:            true,
			},
			"company_id": schema.StringAttribute{
				MarkdownDescription: "Optional workspace/company ID sent via the `x-company-id` header when authenticating with a user-scoped (`seq_user_...`) API key. Can also be set via the `SEQUENZY_COMPANY_ID` environment variable.",
				Optional:            true,
			},
		},
	}
}

func (p *SequenzyProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config SequenzyProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown Sequenzy API Key",
			"The provider cannot create the Sequenzy API client because api_key is unknown. Set api_key to a known value or use the SEQUENZY_API_KEY environment variable.",
		)
	}
	if config.BaseURL.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("base_url"),
			"Unknown Sequenzy Base URL",
			"The provider cannot create the Sequenzy API client because base_url is unknown. Set base_url to a known value or use the SEQUENZY_BASE_URL environment variable.",
		)
	}
	if config.CompanyID.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("company_id"),
			"Unknown Sequenzy Company ID",
			"The provider cannot create the Sequenzy API client because company_id is unknown.",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := os.Getenv("SEQUENZY_API_KEY")
	if !config.APIKey.IsNull() {
		apiKey = config.APIKey.ValueString()
	}

	baseURL := os.Getenv("SEQUENZY_BASE_URL")
	if !config.BaseURL.IsNull() {
		baseURL = config.BaseURL.ValueString()
	}
	if baseURL == "" {
		baseURL = client.DefaultBaseURL
	}

	companyID := os.Getenv("SEQUENZY_COMPANY_ID")
	if !config.CompanyID.IsNull() {
		companyID = config.CompanyID.ValueString()
	}

	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Missing Sequenzy API Key",
			"Configure api_key in the provider block or set the SEQUENZY_API_KEY environment variable.",
		)
		return
	}

	c, err := client.NewClient(client.Config{
		APIKey:    apiKey,
		BaseURL:   baseURL,
		CompanyID: companyID,
		UserAgent: "terraform-provider-sequenzy/" + p.version,
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Sequenzy API Client",
			err.Error(),
		)
		return
	}

	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *SequenzyProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewListResource,
		NewTagResource,
		NewWebhookResource,
		NewTransactionalTemplateResource,
	}
}

func (p *SequenzyProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewListsDataSource,
		NewTagsDataSource,
		NewTemplatesDataSource,
		NewTransactionalTemplatesDataSource,
	}
}
