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
	_ datasource.DataSource              = (*ListsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*ListsDataSource)(nil)
)

// ListsDataSource exposes all subscriber lists in the Sequenzy workspace (`sequenzy_lists`).
type ListsDataSource struct {
	client *client.Client
}

type ListsDataSourceModel struct {
	Lists []ListDataSourceItemModel `tfsdk:"lists"`
}

type ListDataSourceItemModel struct {
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Description            types.String `tfsdk:"description"`
	IsPrivate              types.Bool   `tfsdk:"is_private"`
	AllowMemberUnsubscribe types.Bool   `tfsdk:"allow_member_unsubscribe"`
	UnsubscribeListOnly    types.Bool   `tfsdk:"unsubscribe_list_only"`
	SubscriberCount        types.Int64  `tfsdk:"subscriber_count"`
	ActiveSubscriberCount  types.Int64  `tfsdk:"active_subscriber_count"`
	CreatedAt              types.String `tfsdk:"created_at"`
}

// NewListsDataSource returns a new ListsDataSource instance.
func NewListsDataSource() datasource.DataSource {
	return &ListsDataSource{}
}

func (d *ListsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lists"
}

func (d *ListsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all subscriber lists in the Sequenzy workspace via `GET /api/v1/lists`.",
		Attributes: map[string]schema.Attribute{
			"lists": schema.ListNestedAttribute{
				MarkdownDescription: "Subscriber lists in the workspace.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Unique identifier of the list.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Display name of the list.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Optional description of the list.",
							Computed:            true,
						},
						"is_private": schema.BoolAttribute{
							MarkdownDescription: "Whether the list is hidden from subscriber preference centers.",
							Computed:            true,
						},
						"allow_member_unsubscribe": schema.BoolAttribute{
							MarkdownDescription: "Whether members can unsubscribe from this list individually.",
							Computed:            true,
						},
						"unsubscribe_list_only": schema.BoolAttribute{
							MarkdownDescription: "Whether unsubscribing removes the contact from this list only.",
							Computed:            true,
						},
						"subscriber_count": schema.Int64Attribute{
							MarkdownDescription: "Total number of subscribers in the list.",
							Computed:            true,
						},
						"active_subscriber_count": schema.Int64Attribute{
							MarkdownDescription: "Number of active subscribed contacts in the list.",
							Computed:            true,
						},
						"created_at": schema.StringAttribute{
							MarkdownDescription: "Timestamp when the list was created.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *ListsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ListsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	items, err := d.client.ListLists(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Sequenzy Lists", err.Error())
		return
	}

	state := ListsDataSourceModel{
		Lists: make([]ListDataSourceItemModel, 0, len(items)),
	}
	for _, item := range items {
		desc := types.StringNull()
		if item.Description != nil {
			desc = types.StringValue(*item.Description)
		}
		createdAt := types.StringNull()
		if item.CreatedAt != "" {
			createdAt = types.StringValue(item.CreatedAt)
		}
		state.Lists = append(state.Lists, ListDataSourceItemModel{
			ID:                     types.StringValue(item.ID),
			Name:                   types.StringValue(item.Name),
			Description:            desc,
			IsPrivate:              types.BoolValue(item.IsPrivate),
			AllowMemberUnsubscribe: types.BoolValue(item.AllowMemberUnsubscribe),
			UnsubscribeListOnly:    types.BoolValue(item.UnsubscribeListOnly),
			SubscriberCount:        types.Int64Value(item.SubscriberCount),
			ActiveSubscriberCount:  types.Int64Value(item.ActiveSubscriberCount),
			CreatedAt:              createdAt,
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
