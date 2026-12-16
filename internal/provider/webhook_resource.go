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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*WebhookResource)(nil)
	_ resource.ResourceWithConfigure   = (*WebhookResource)(nil)
	_ resource.ResourceWithImportState = (*WebhookResource)(nil)
)

// WebhookResource manages a Sequenzy outbound webhook endpoint (`sequenzy_webhook`).
type WebhookResource struct {
	client *client.Client
}

// WebhookResourceModel maps Terraform state for `sequenzy_webhook`.
type WebhookResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	URL           types.String `tfsdk:"url"`
	Events        types.Set    `tfsdk:"events"`
	Status        types.String `tfsdk:"status"`
	SigningSecret types.String `tfsdk:"signing_secret"`
	CreatedAt     types.String `tfsdk:"created_at"`
	UpdatedAt     types.String `tfsdk:"updated_at"`
}

// NewWebhookResource returns a new WebhookResource instance.
func NewWebhookResource() resource.Resource {
	return &WebhookResource{}
}

func (r *WebhookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook"
}

func (r *WebhookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sequenzy outbound webhook endpoint via `/api/v1/webhooks`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier of the outbound webhook endpoint.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the webhook endpoint (1 to 255 characters).",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 255),
				},
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "HTTPS destination URL that receives signed Sequenzy webhook deliveries.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"events": schema.SetAttribute{
				MarkdownDescription: "Set of event types subscribed by this webhook (for example `email.delivered`, `email.bounced`, `subscriber.created`). When omitted, Sequenzy subscribes to its default event set.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Delivery status of the webhook endpoint: `enabled` or `disabled`. Defaults to `enabled`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("enabled"),
				Validators: []validator.String{
					stringvalidator.OneOf("enabled", "disabled"),
				},
			},
			"signing_secret": schema.StringAttribute{
				MarkdownDescription: "HMAC signing secret generated on creation. Sequenzy only returns the full secret once upon creation; Terraform preserves it in state across reads and updates.",
				Computed:            true,
				Sensitive:           true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp when the webhook endpoint was created.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Timestamp when the webhook endpoint was last updated.",
				Computed:            true,
			},
		},
	}
}

func (r *WebhookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *WebhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WebhookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := client.CreateWebhookRequest{
		Name: plan.Name.ValueString(),
		URL:  plan.URL.ValueString(),
	}
	if !plan.Events.IsNull() && !plan.Events.IsUnknown() {
		var events []string
		resp.Diagnostics.Append(plan.Events.ElementsAs(ctx, &events, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload.Events = events
	}

	created, err := r.client.CreateWebhook(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Sequenzy Webhook", err.Error())
		return
	}

	signingSecret := created.SigningSecret
	current := created

	// POST /webhooks always creates endpoints as "enabled". If configured as "disabled",
	// follow up with PATCH /webhooks/{id} to match the desired state.
	if !plan.Status.IsNull() && !plan.Status.IsUnknown() && plan.Status.ValueString() == "disabled" {
		disabled := "disabled"
		updated, err := r.client.UpdateWebhook(ctx, created.ID, client.UpdateWebhookRequest{
			Status: &disabled,
		})
		if err != nil {
			resp.Diagnostics.AddError("Error Setting Initial Sequenzy Webhook Status", err.Error())
			return
		}
		current = updated
	}

	resp.Diagnostics.Append(applyWebhookToModel(ctx, current, &plan, types.StringNull())...)
	if signingSecret != "" {
		plan.SigningSecret = types.StringValue(signingSecret)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WebhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WebhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	priorSecret := state.SigningSecret

	item, err := r.client.GetWebhook(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Sequenzy Webhook", err.Error())
		return
	}

	resp.Diagnostics.Append(applyWebhookToModel(ctx, item, &state, priorSecret)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *WebhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, prior WebhookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	endpointURL := plan.URL.ValueString()
	status := plan.Status.ValueString()
	payload := client.UpdateWebhookRequest{
		Name:   &name,
		URL:    &endpointURL,
		Status: &status,
	}

	if !plan.Events.IsNull() && !plan.Events.IsUnknown() {
		var events []string
		resp.Diagnostics.Append(plan.Events.ElementsAs(ctx, &events, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		payload.Events = &events
	}

	updated, err := r.client.UpdateWebhook(ctx, prior.ID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Sequenzy Webhook", err.Error())
		return
	}

	resp.Diagnostics.Append(applyWebhookToModel(ctx, updated, &plan, prior.SigningSecret)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WebhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state WebhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteWebhook(ctx, state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting Sequenzy Webhook", err.Error())
		return
	}
}

func (r *WebhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func applyWebhookToModel(ctx context.Context, item *client.Webhook, model *WebhookResourceModel, priorSecret types.String) diag.Diagnostics {
	var diags diag.Diagnostics

	model.ID = types.StringValue(item.ID)
	model.Name = types.StringValue(item.Name)
	model.URL = types.StringValue(item.URL)
	model.Status = types.StringValue(item.Status)

	events := item.Events
	if events == nil {
		events = []string{}
	}
	eventsSet, d := types.SetValueFrom(ctx, types.StringType, events)
	diags.Append(d...)
	model.Events = eventsSet

	if item.SigningSecret != "" {
		model.SigningSecret = types.StringValue(item.SigningSecret)
	} else {
		model.SigningSecret = priorSecret
	}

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
