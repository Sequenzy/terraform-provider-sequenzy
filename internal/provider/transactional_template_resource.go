package provider

import (
	"context"
	"fmt"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	_ resource.Resource                = (*TransactionalTemplateResource)(nil)
	_ resource.ResourceWithConfigure   = (*TransactionalTemplateResource)(nil)
	_ resource.ResourceWithImportState = (*TransactionalTemplateResource)(nil)
)

// TransactionalTemplateResource manages a Sequenzy transactional email template (`sequenzy_transactional_template`).
type TransactionalTemplateResource struct {
	client *client.Client
}

// TransactionalTemplateResourceModel maps Terraform state for `sequenzy_transactional_template`.
type TransactionalTemplateResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Slug        types.String `tfsdk:"slug"`
	Subject     types.String `tfsdk:"subject"`
	PreviewText types.String `tfsdk:"preview_text"`
	HTML        types.String `tfsdk:"html"`
	Enabled     types.Bool   `tfsdk:"enabled"`
	Labels      types.Set    `tfsdk:"labels"`
	EmailID     types.String `tfsdk:"email_id"`
	ManagedBy   types.String `tfsdk:"managed_by"`
	Variables   types.List   `tfsdk:"variables"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

// NewTransactionalTemplateResource returns a new TransactionalTemplateResource instance.
func NewTransactionalTemplateResource() resource.Resource {
	return &TransactionalTemplateResource{}
}

func (r *TransactionalTemplateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_transactional_template"
}

func (r *TransactionalTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sequenzy saved transactional email template via `/api/v1/transactional`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier of the transactional email template.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the transactional email template.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"slug": schema.StringAttribute{
				MarkdownDescription: "Unique API slug used when sending this template. Generated from `name` if omitted. Changing `slug` forces replacement.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"subject": schema.StringAttribute{
				MarkdownDescription: "Email subject line (supports Sequenzy template variables such as `{{name}}`).",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"preview_text": schema.StringAttribute{
				MarkdownDescription: "Optional inbox preview/preheader text.",
				Optional:            true,
			},
			"html": schema.StringAttribute{
				MarkdownDescription: "Raw HTML body content for the transactional email template.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the transactional template is enabled for sending. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"labels": schema.SetAttribute{
				MarkdownDescription: "Optional set of label names applied to the template.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
			},
			"email_id": schema.StringAttribute{
				MarkdownDescription: "Identifier of the linked Sequenzy email content record.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"managed_by": schema.StringAttribute{
				MarkdownDescription: "Management mode of the template (typically `template` or `code`).",
				Computed:            true,
			},
			"variables": schema.ListAttribute{
				MarkdownDescription: "Template variable names automatically extracted by Sequenzy from the subject, preview text, and body.",
				ElementType:         types.StringType,
				Computed:            true,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp when the transactional template was created.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp when the transactional template was last updated.",
				Computed:            true,
			},
		},
	}
}

func (r *TransactionalTemplateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *TransactionalTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TransactionalTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	enabled := plan.Enabled.ValueBool()
	payload := client.CreateTransactionalRequest{
		Name:    plan.Name.ValueString(),
		Subject: plan.Subject.ValueString(),
		HTML:    plan.HTML.ValueString(),
		Enabled: &enabled,
	}
	if !plan.Slug.IsNull() && !plan.Slug.IsUnknown() {
		payload.Slug = plan.Slug.ValueString()
	}
	if !plan.PreviewText.IsNull() && !plan.PreviewText.IsUnknown() {
		pt := plan.PreviewText.ValueString()
		payload.PreviewText = &pt
	}
	if !plan.Labels.IsNull() && !plan.Labels.IsUnknown() {
		var labels []string
		resp.Diagnostics.Append(plan.Labels.ElementsAs(ctx, &labels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload.Labels = labels
	}

	created, err := r.client.CreateTransactional(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Sequenzy Transactional Template", err.Error())
		return
	}

	resp.Diagnostics.Append(applyTransactionalToModel(ctx, created, &plan, plan.HTML)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TransactionalTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TransactionalTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	priorHTML := state.HTML

	item, err := r.client.GetTransactional(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Sequenzy Transactional Template", err.Error())
		return
	}

	resp.Diagnostics.Append(applyTransactionalToModel(ctx, item, &state, priorHTML)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TransactionalTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, prior TransactionalTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	subject := plan.Subject.ValueString()
	html := plan.HTML.ValueString()
	enabled := plan.Enabled.ValueBool()

	payload := client.UpdateTransactionalRequest{
		Name:    &name,
		Subject: &subject,
		HTML:    &html,
		Enabled: &enabled,
	}

	if !plan.PreviewText.Equal(prior.PreviewText) {
		payload.PreviewTextSet = true
		if !plan.PreviewText.IsNull() {
			pt := plan.PreviewText.ValueString()
			payload.PreviewText = &pt
		}
	}

	if !plan.Labels.IsUnknown() {
		if plan.Labels.IsNull() {
			empty := []string{}
			payload.Labels = &empty
		} else {
			var labels []string
			resp.Diagnostics.Append(plan.Labels.ElementsAs(ctx, &labels, false)...)
			if resp.Diagnostics.HasError() {
				return
			}
			payload.Labels = &labels
		}
	}

	updated, err := r.client.UpdateTransactional(ctx, prior.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Sequenzy Transactional Template", err.Error())
		return
	}

	resp.Diagnostics.Append(applyTransactionalToModel(ctx, updated, &plan, plan.HTML)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TransactionalTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TransactionalTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteTransactional(ctx, state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting Sequenzy Transactional Template", err.Error())
		return
	}
}

func (r *TransactionalTemplateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func applyTransactionalToModel(ctx context.Context, item *client.TransactionalTemplate, model *TransactionalTemplateResourceModel, fallbackHTML types.String) diag.Diagnostics {
	var diags diag.Diagnostics

	model.ID = types.StringValue(item.ID)
	model.Name = types.StringValue(item.Name)
	model.Slug = types.StringValue(item.Slug)
	model.EmailID = types.StringValue(item.EmailID)
	model.Enabled = types.BoolValue(item.Enabled)

	if item.Subject != nil {
		model.Subject = types.StringValue(*item.Subject)
	} else {
		model.Subject = types.StringNull()
	}

	if item.PreviewText != nil {
		model.PreviewText = types.StringValue(*item.PreviewText)
	} else {
		model.PreviewText = types.StringNull()
	}

	if rawHTML, ok := item.ExtractRawHTML(); ok {
		model.HTML = types.StringValue(rawHTML)
	} else {
		model.HTML = fallbackHTML
	}

	if item.ManagedBy != "" {
		model.ManagedBy = types.StringValue(item.ManagedBy)
	} else {
		model.ManagedBy = types.StringNull()
	}

	labels := item.Labels
	if labels == nil {
		labels = []string{}
	}
	labelsSet, d := types.SetValueFrom(ctx, types.StringType, labels)
	diags.Append(d...)
	model.Labels = labelsSet

	vars := item.Variables
	if vars == nil {
		vars = []string{}
	}
	varsList, d := types.ListValueFrom(ctx, types.StringType, vars)
	diags.Append(d...)
	model.Variables = varsList

	if item.CreatedAt != "" {
		model.CreatedAt = types.StringValue(item.CreatedAt)
	} else {
		model.CreatedAt = types.StringNull()
	}
	if item.UpdatedAt != "" {
		model.UpdatedAt = types.StringValue(item.UpdatedAt)
	} else {
		model.UpdatedAt = types.StringNull()
	}

	return diags
}
