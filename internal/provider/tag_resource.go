package provider

import (
	"context"
	"fmt"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*TagResource)(nil)
	_ resource.ResourceWithConfigure   = (*TagResource)(nil)
	_ resource.ResourceWithImportState = (*TagResource)(nil)
)

// TagResource manages a Sequenzy tag definition (`sequenzy_tag`).
type TagResource struct {
	client *client.Client
}

// TagResourceModel maps Terraform state for `sequenzy_tag`.
type TagResourceModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Color    types.String `tfsdk:"color"`
	IsSystem types.Bool   `tfsdk:"is_system"`
}

// NewTagResource returns a new TagResource instance.
func NewTagResource() resource.Resource {
	return &TagResource{}
}

func (r *TagResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tag"
}

func (r *TagResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sequenzy tag definition via `/api/v1/tags`. Sequenzy normalizes tag names to lowercase with hyphens instead of spaces.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier of the tag.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Tag name. Use lowercase hyphenated names (e.g., `vip-customer`) to match Sequenzy server normalization.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Badge color for the tag (`gray`, `red`, `orange`, `amber`, `yellow`, `lime`, `green`, `emerald`, `teal`, `cyan`, `sky`, `blue`, `indigo`, `violet`, `purple`, `fuchsia`, `pink`, `rose`). Defaults to `gray`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("gray"),
				Validators: []validator.String{
					stringvalidator.OneOf(client.AvailableTagColors...),
				},
			},
			"is_system": schema.BoolAttribute{
				MarkdownDescription: "Whether this tag is a Sequenzy system tag.",
				Computed:            true,
			},
		},
	}
}

func (r *TagResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T.", req.ProviderData),
		)
		return
	}
	r.client = c
}

func (r *TagResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TagResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := client.CreateTagRequest{
		Name:  plan.Name.ValueString(),
		Color: plan.Color.ValueString(),
	}

	created, err := r.client.CreateTag(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Sequenzy Tag", err.Error())
		return
	}

	applyTagToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TagResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TagResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err := r.client.GetTag(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Sequenzy Tag", err.Error())
		return
	}

	applyTagToModel(item, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TagResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, prior TagResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := client.UpdateTagRequest{}
	if !plan.Name.Equal(prior.Name) {
		name := plan.Name.ValueString()
		payload.Name = &name
	}
	if !plan.Color.Equal(prior.Color) {
		color := plan.Color.ValueString()
		payload.Color = &color
	}
	// PATCH /tags/:tagId requires at least one of name or color.
	if payload.Name == nil && payload.Color == nil {
		color := plan.Color.ValueString()
		payload.Color = &color
	}

	updated, err := r.client.UpdateTag(ctx, prior.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Sequenzy Tag", err.Error())
		return
	}

	applyTagToModel(updated, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TagResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TagResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteTag(ctx, state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting Sequenzy Tag", err.Error())
		return
	}
}

func (r *TagResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func applyTagToModel(item *client.Tag, model *TagResourceModel) {
	model.ID = types.StringValue(item.ID)
	model.Name = types.StringValue(item.Name)
	model.Color = types.StringValue(item.Color)
	model.IsSystem = types.BoolValue(item.IsSystem)
}
