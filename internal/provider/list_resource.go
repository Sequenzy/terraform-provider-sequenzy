package provider

import (
	"context"
	"fmt"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*ListResource)(nil)
	_ resource.ResourceWithConfigure   = (*ListResource)(nil)
	_ resource.ResourceWithImportState = (*ListResource)(nil)
)

// ListResource manages a Sequenzy subscriber list (`sequenzy_list`).
type ListResource struct {
	client *client.Client
}

// ListResourceModel maps Terraform state for `sequenzy_list`.
type ListResourceModel struct {
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Description            types.String `tfsdk:"description"`
	IsPrivate              types.Bool   `tfsdk:"is_private"`
	AllowMemberUnsubscribe types.Bool   `tfsdk:"allow_member_unsubscribe"`
	UnsubscribeListOnly    types.Bool   `tfsdk:"unsubscribe_list_only"`
	CreatedAt              types.String `tfsdk:"created_at"`
}

// NewListResource returns a new ListResource instance.
func NewListResource() resource.Resource {
	return &ListResource{}
}

func (r *ListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_list"
}

func (r *ListResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sequenzy subscriber list via `/api/v1/lists`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier of the list.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the subscriber list.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description of the subscriber list.",
				Optional:            true,
			},
			"is_private": schema.BoolAttribute{
				MarkdownDescription: "Whether the list is hidden from subscriber preference centers. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"allow_member_unsubscribe": schema.BoolAttribute{
				MarkdownDescription: "Whether members can unsubscribe from this list individually in preference centers. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"unsubscribe_list_only": schema.BoolAttribute{
				MarkdownDescription: "Whether unsubscribing from emails sent to this list removes the subscriber from this list only instead of globally. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp when the list was created.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *ListResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ListResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := client.CreateListRequest{
		Name: plan.Name.ValueString(),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		desc := plan.Description.ValueString()
		payload.Description = &desc
	}
	if !plan.IsPrivate.IsNull() && !plan.IsPrivate.IsUnknown() {
		v := plan.IsPrivate.ValueBool()
		payload.IsPrivate = &v
	}
	if !plan.AllowMemberUnsubscribe.IsNull() && !plan.AllowMemberUnsubscribe.IsUnknown() {
		v := plan.AllowMemberUnsubscribe.ValueBool()
		payload.AllowMemberUnsubscribe = &v
	}
	if !plan.UnsubscribeListOnly.IsNull() && !plan.UnsubscribeListOnly.IsUnknown() {
		v := plan.UnsubscribeListOnly.ValueBool()
		payload.UnsubscribeListOnly = &v
	}

	created, err := r.client.CreateList(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Sequenzy List", err.Error())
		return
	}

	applyListToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ListResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	item, err := r.client.GetList(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Sequenzy List", err.Error())
		return
	}

	applyListToModel(item, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ListResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, prior ListResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	isPrivate := plan.IsPrivate.ValueBool()
	allowMemberUnsub := plan.AllowMemberUnsubscribe.ValueBool()
	unsubListOnly := plan.UnsubscribeListOnly.ValueBool()

	payload := client.UpdateListRequest{
		Name:                   &name,
		IsPrivate:              &isPrivate,
		AllowMemberUnsubscribe: &allowMemberUnsub,
		UnsubscribeListOnly:    &unsubListOnly,
	}

	if !plan.Description.Equal(prior.Description) {
		payload.DescriptionSet = true
		if !plan.Description.IsNull() {
			desc := plan.Description.ValueString()
			payload.Description = &desc
		}
	}

	updated, err := r.client.UpdateList(ctx, prior.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Sequenzy List", err.Error())
		return
	}

	applyListToModel(updated, &plan)
	if plan.CreatedAt.IsNull() && !prior.CreatedAt.IsNull() {
		plan.CreatedAt = prior.CreatedAt
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ListResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteList(ctx, state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting Sequenzy List", err.Error())
		return
	}
}

func (r *ListResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func applyListToModel(item *client.List, model *ListResourceModel) {
	model.ID = types.StringValue(item.ID)
	model.Name = types.StringValue(item.Name)
	if item.Description != nil {
		model.Description = types.StringValue(*item.Description)
	} else {
		model.Description = types.StringNull()
	}
	model.IsPrivate = types.BoolValue(item.IsPrivate)
	model.AllowMemberUnsubscribe = types.BoolValue(item.AllowMemberUnsubscribe)
	model.UnsubscribeListOnly = types.BoolValue(item.UnsubscribeListOnly)
	if item.CreatedAt != "" {
		model.CreatedAt = types.StringValue(item.CreatedAt)
	} else {
		model.CreatedAt = types.StringNull()
	}
}
