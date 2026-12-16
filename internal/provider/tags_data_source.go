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
	_ datasource.DataSource              = (*TagsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*TagsDataSource)(nil)
)

// TagsDataSource exposes all tag definitions in the Sequenzy workspace (`sequenzy_tags`).
type TagsDataSource struct {
	client *client.Client
}

type TagsDataSourceModel struct {
	Tags []TagDataSourceItemModel `tfsdk:"tags"`
}

type TagDataSourceItemModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Color    types.String `tfsdk:"color"`
	IsSystem types.Bool   `tfsdk:"is_system"`
}

// NewTagsDataSource returns a new TagsDataSource instance.
func NewTagsDataSource() datasource.DataSource {
	return &TagsDataSource{}
}

func (d *TagsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tags"
}

func (d *TagsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all tag definitions in the Sequenzy workspace via `GET /api/v1/tags`.",
		Attributes: map[string]schema.Attribute{
			"tags": schema.ListNestedAttribute{
				MarkdownDescription: "Tag definitions in the workspace.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Unique identifier of the tag.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Normalized tag name.",
							Computed:            true,
						},
						"color": schema.StringAttribute{
							MarkdownDescription: "Badge color of the tag.",
							Computed:            true,
						},
						"is_system": schema.BoolAttribute{
							MarkdownDescription: "Whether this tag is a Sequenzy system tag.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *TagsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *TagsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.client.ListTags(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Sequenzy Tags", err.Error())
		return
	}

	state := TagsDataSourceModel{
		Tags: make([]TagDataSourceItemModel, 0, len(items)),
	}
	for _, item := range items {
		state.Tags = append(state.Tags, TagDataSourceItemModel{
			ID:       types.StringValue(item.ID),
			Name:     types.StringValue(item.Name),
			Color:    types.StringValue(item.Color),
			IsSystem: types.BoolValue(item.IsSystem),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
