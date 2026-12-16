package provider

import (
	"context"
	"fmt"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = (*TemplatesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*TemplatesDataSource)(nil)
)

// TemplatesDataSource lists email templates via GET /api/v1/templates (`sequenzy_templates`).
type TemplatesDataSource struct {
	client *client.Client
}

type TemplatesDataSourceModel struct {
	IsTemplate types.Bool                    `tfsdk:"is_template"`
	Label      types.String                  `tfsdk:"label"`
	Templates  []TemplateDataSourceItemModel `tfsdk:"templates"`
}

type TemplateDataSourceItemModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Subject     types.String `tfsdk:"subject"`
	PreviewText types.String `tfsdk:"preview_text"`
	EmailPreset types.String `tfsdk:"email_preset"`
	Labels      types.List   `tfsdk:"labels"`
	IsTemplate  types.Bool   `tfsdk:"is_template"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

// NewTemplatesDataSource returns a new TemplatesDataSource instance.
func NewTemplatesDataSource() datasource.DataSource {
	return &TemplatesDataSource{}
}

func (d *TemplatesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_templates"
}

func (d *TemplatesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists email templates in the Sequenzy workspace via `GET /api/v1/templates`.",
		Attributes: map[string]schema.Attribute{
			"is_template": schema.BoolAttribute{
				MarkdownDescription: "Optional filter for reusable templates (`true`) or non-template email records (`false`).",
				Optional:            true,
			},
			"label": schema.StringAttribute{
				MarkdownDescription: "Optional label name filter.",
				Optional:            true,
			},
			"templates": schema.ListNestedAttribute{
				MarkdownDescription: "Email templates returned by Sequenzy.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Unique identifier of the email template.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Display name of the template.",
							Computed:            true,
						},
						"subject": schema.StringAttribute{
							MarkdownDescription: "Subject line of the template.",
							Computed:            true,
						},
						"preview_text": schema.StringAttribute{
							MarkdownDescription: "Optional preview/preheader text.",
							Computed:            true,
						},
						"email_preset": schema.StringAttribute{
							MarkdownDescription: "Email preset (for example `branded` or `plain`).",
							Computed:            true,
						},
						"labels": schema.ListAttribute{
							MarkdownDescription: "Labels attached to the template.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"is_template": schema.BoolAttribute{
							MarkdownDescription: "Whether this record is marked as a reusable template.",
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

func (d *TemplatesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *TemplatesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config TemplatesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opts := client.ListTemplatesOptions{}
	if !config.IsTemplate.IsNull() && !config.IsTemplate.IsUnknown() {
		v := config.IsTemplate.ValueBool()
		opts.IsTemplate = &v
	}
	if !config.Label.IsNull() && !config.Label.IsUnknown() {
		opts.Label = config.Label.ValueString()
	}

	items, err := d.client.ListTemplates(ctx, opts)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Sequenzy Templates", err.Error())
		return
	}

	state := TemplatesDataSourceModel{
		IsTemplate: config.IsTemplate,
		Label:      config.Label,
		Templates:  make([]TemplateDataSourceItemModel, 0, len(items)),
	}
	for _, item := range items {
		previewText := types.StringNull()
		if item.PreviewText != nil {
			previewText = types.StringValue(*item.PreviewText)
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
		state.Templates = append(state.Templates, TemplateDataSourceItemModel{
			ID:          types.StringValue(item.ID),
			Name:        types.StringValue(item.Name),
			Subject:     types.StringValue(item.Subject),
			PreviewText: previewText,
			EmailPreset: types.StringValue(item.EmailPreset),
			Labels:      labelsList,
			IsTemplate:  types.BoolValue(item.IsTemplate),
			CreatedAt:   types.StringValue(item.CreatedAt),
			UpdatedAt:   types.StringValue(item.UpdatedAt),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
