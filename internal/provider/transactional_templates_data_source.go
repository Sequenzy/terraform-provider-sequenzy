package provider

import (
	"context"
	"fmt"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = (*TransactionalTemplatesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*TransactionalTemplatesDataSource)(nil)
)

// TransactionalTemplatesDataSource lists transactional email templates via GET /api/v1/transactional.
type TransactionalTemplatesDataSource struct {
	client *client.Client
}

type TransactionalTemplatesDataSourceModel struct {
	Search    types.String                               `tfsdk:"search"`
	Status    types.String                               `tfsdk:"status"`
	Label     types.String                               `tfsdk:"label"`
	Templates []TransactionalTemplateDataSourceItemModel `tfsdk:"templates"`
}

type TransactionalTemplateDataSourceItemModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Slug        types.String `tfsdk:"slug"`
	EmailID     types.String `tfsdk:"email_id"`
	Subject     types.String `tfsdk:"subject"`
	EmailPreset types.String `tfsdk:"email_preset"`
	Enabled     types.Bool   `tfsdk:"enabled"`
	ManagedBy   types.String `tfsdk:"managed_by"`
	Labels      types.List   `tfsdk:"labels"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

// NewTransactionalTemplatesDataSource returns a new TransactionalTemplatesDataSource instance.
func NewTransactionalTemplatesDataSource() datasource.DataSource {
	return &TransactionalTemplatesDataSource{}
}

func (d *TransactionalTemplatesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_transactional_templates"
}

func (d *TransactionalTemplatesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists saved transactional email templates in the Sequenzy workspace via `GET /api/v1/transactional`.",
		Attributes: map[string]schema.Attribute{
			"search": schema.StringAttribute{
				MarkdownDescription: "Optional search filter matching name, slug, or subject.",
				Optional:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Optional status filter: `all`, `active`, or `disabled`.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("all", "active", "disabled"),
				},
			},
			"label": schema.StringAttribute{
				MarkdownDescription: "Optional label name filter.",
				Optional:            true,
			},
			"templates": schema.ListNestedAttribute{
				MarkdownDescription: "Transactional email templates returned by Sequenzy.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Unique identifier of the transactional email template.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Display name of the template.",
							Computed:            true,
						},
						"slug": schema.StringAttribute{
							MarkdownDescription: "Unique API slug of the template.",
							Computed:            true,
						},
						"email_id": schema.StringAttribute{
							MarkdownDescription: "Identifier of the linked email body record.",
							Computed:            true,
						},
						"subject": schema.StringAttribute{
							MarkdownDescription: "Subject line of the transactional email.",
							Computed:            true,
						},
						"email_preset": schema.StringAttribute{
							MarkdownDescription: "Derived email preset (for example `branded` or `plain`).",
							Computed:            true,
						},
						"enabled": schema.BoolAttribute{
							MarkdownDescription: "Whether sending is enabled for this template.",
							Computed:            true,
						},
						"managed_by": schema.StringAttribute{
							MarkdownDescription: "Management mode (`template` or `code`).",
							Computed:            true,
						},
						"labels": schema.ListAttribute{
							MarkdownDescription: "Labels attached to the template.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"created_at": schema.StringAttribute{
							MarkdownDescription: "Timestamp when the template was created.",
							Computed:            true,
						},
						"updated_at": schema.StringAttribute{
							MarkdownDescription: "Timestamp when the template was last updated.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *TransactionalTemplatesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData),
		)
		return
	}
	d.client = c
}

func (d *TransactionalTemplatesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TransactionalTemplatesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := client.ListTransactionalOptions{}
	if !config.Search.IsNull() && !config.Search.IsUnknown() {
		opts.Search = config.Search.ValueString()
	}
	if !config.Status.IsNull() && !config.Status.IsUnknown() {
		opts.Status = config.Status.ValueString()
	}
	if !config.Label.IsNull() && !config.Label.IsUnknown() {
		opts.Label = config.Label.ValueString()
	}

	items, err := d.client.ListTransactional(ctx, opts)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Sequenzy Transactional Templates", err.Error())
		return
	}

	state := TransactionalTemplatesDataSourceModel{
		Search:    config.Search,
		Status:    config.Status,
		Label:     config.Label,
		Templates: make([]TransactionalTemplateDataSourceItemModel, 0, len(items)),
	}
	for _, item := range items {
		subject := types.StringNull()
		if item.Subject != nil {
			subject = types.StringValue(*item.Subject)
		}
		preset := types.StringNull()
		if item.EmailPreset != nil {
			preset = types.StringValue(*item.EmailPreset)
		}
		labels := item.Labels
		if labels == nil {
			labels = []string{}
		}
		labelsList, diags := types.ListValueFrom(ctx, types.StringType, labels)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		state.Templates = append(state.Templates, TransactionalTemplateDataSourceItemModel{
			ID:          types.StringValue(item.ID),
			Name:        types.StringValue(item.Name),
			Slug:        types.StringValue(item.Slug),
			EmailID:     types.StringValue(item.EmailID),
			Subject:     subject,
			EmailPreset: preset,
			Enabled:     types.BoolValue(item.Enabled),
			ManagedBy:   types.StringValue(item.ManagedBy),
			Labels:      labelsList,
			CreatedAt:   types.StringValue(item.CreatedAt),
			UpdatedAt:   types.StringValue(item.UpdatedAt),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
