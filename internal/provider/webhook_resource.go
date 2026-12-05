// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*webhookResource)(nil)
	_ resource.ResourceWithConfigure   = (*webhookResource)(nil)
	_ resource.ResourceWithImportState = (*webhookResource)(nil)
)

// webhookResource is the huggingface_webhook resource: an address the Hub
// calls when something changes in what it watches.
type webhookResource struct {
	client *client.Client
}

// webhookModel is the state of the resource.
type webhookModel struct {
	ID       types.String `tfsdk:"id"`
	URL      types.String `tfsdk:"url"`
	Watched  types.Set    `tfsdk:"watched"`
	Domains  types.Set    `tfsdk:"domains"`
	Secret   types.String `tfsdk:"secret"`
	Disabled types.Bool   `tfsdk:"disabled"`
}

// webhookWatchedModel is something a webhook watches.
type webhookWatchedModel struct {
	Type types.String `tfsdk:"type"`
	Name types.String `tfsdk:"name"`
}

var webhookWatchedType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"type": types.StringType,
	"name": types.StringType,
}}

// NewWebhookResource returns the huggingface_webhook resource.
func NewWebhookResource() resource.Resource {
	return &webhookResource{}
}

func (r *webhookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook"
}

func (r *webhookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A webhook of the owner of the token: an address the Hub calls when something " +
			"changes in the repositories, the users or the organizations it watches.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the webhook.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"url": schema.StringAttribute{
				Description: "Address the Hub sends the events to.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"watched": schema.SetNestedAttribute{
				Description: "What the webhook watches: at least one repository, user or organization.",
				Required:    true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Description: "Kind of what is watched: `model`, `dataset`, `space`, `bucket`, `kernel` " +
								"or `container` for one repository, `user` or `org` for everything an account owns.",
							Required: true,
							Validators: []validator.String{
								stringvalidator.OneOf(client.WebhookWatchedTypes...),
							},
						},
						"name": schema.StringAttribute{
							Description: "Name of what is watched: `namespace/name` for a repository, the name of " +
								"the user or of the organization otherwise.",
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
					},
				},
			},
			"domains": schema.SetAttribute{
				Description: "Kinds of events the webhook receives: `repo` (changes of a repository) " +
					"and `discussion` (discussions, pull requests and their comments). At least one.",
				Required:    true,
				ElementType: types.StringType,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(stringvalidator.OneOf(client.WebhookDomains...)),
				},
			},
			"secret": schema.StringAttribute{
				Description: "Secret the Hub sends in the `X-Webhook-Secret` header of every call, for the " +
					"receiver to check where the call comes from. The Hub never gives it back: it is stored " +
					"in the state, and an imported webhook keeps its secret until one is configured.",
				Optional:  true,
				Sensitive: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"disabled": schema.BoolAttribute{
				Description: "Whether the webhook is disabled: it is kept but the Hub does not call it. " +
					"The Hub also disables a webhook whose address keeps failing. Defaults to `false`.",
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
			},
		},
	}
}

func (r *webhookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// webhookOptions reads what the plan asks for, without the secret.
func webhookOptions(ctx context.Context, plan *webhookModel, diags *diag.Diagnostics) client.WebhookOptions {
	opts := client.WebhookOptions{URL: plan.URL.ValueString()}
	var watched []webhookWatchedModel
	diags.Append(plan.Watched.ElementsAs(ctx, &watched, false)...)
	for _, w := range watched {
		opts.Watched = append(opts.Watched, client.WebhookWatched{Type: w.Type.ValueString(), Name: w.Name.ValueString()})
	}
	diags.Append(plan.Domains.ElementsAs(ctx, &opts.Domains, false)...)
	return opts
}

// setWebhook writes what the Hub says of a webhook into the model. The
// secret is the one of the model, unless the webhook has none anymore.
func setWebhook(ctx context.Context, m *webhookModel, w *client.Webhook, diags *diag.Diagnostics) {
	m.ID = types.StringValue(w.ID)
	m.URL = types.StringValue(w.URL)
	watched := make([]webhookWatchedModel, 0, len(w.Watched))
	for _, each := range w.Watched {
		watched = append(watched, webhookWatchedModel{Type: types.StringValue(each.Type), Name: types.StringValue(each.Name)})
	}
	var d diag.Diagnostics
	m.Watched, d = types.SetValueFrom(ctx, webhookWatchedType, watched)
	diags.Append(d...)
	m.Domains, d = types.SetValueFrom(ctx, types.StringType, w.Domains)
	diags.Append(d...)
	m.Disabled = types.BoolValue(w.Disabled)
	if !w.HasSecret {
		m.Secret = types.StringNull()
	}
}

func (r *webhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan webhookModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	opts := webhookOptions(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	opts.Secret = plan.Secret.ValueStringPointer()
	webhook, err := r.client.CreateWebhook(ctx, opts)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to create the webhook to "+opts.URL, err)
		return
	}
	// The webhook exists: it is in the state whatever happens next.
	disable := plan.Disabled.ValueBool()
	setWebhook(ctx, &plan, webhook, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if !disable || resp.Diagnostics.HasError() {
		return
	}
	webhook, err = r.client.SetWebhookDisabled(ctx, webhook.ID, true)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to disable the webhook "+plan.ID.ValueString(), err)
		return
	}
	setWebhook(ctx, &plan, webhook, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state webhookModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	webhook, err := r.client.GetWebhook(ctx, state.ID.ValueString())
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the webhook "+state.ID.ValueString(), err)
		return
	}
	setWebhook(ctx, &state, webhook, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *webhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state webhookModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	opts := webhookOptions(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.ID.ValueString()
	// Without a secret in the configuration, the one the state knows is
	// removed; a secret the state does not know, of an imported webhook,
	// is kept.
	switch {
	case !plan.Secret.IsNull():
		opts.Secret = plan.Secret.ValueStringPointer()
	case !state.Secret.IsNull():
		none := ""
		opts.Secret = &none
	}
	webhook, err := r.client.UpdateWebhook(ctx, id, opts)
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to update the webhook "+id, err)
		return
	}
	if disable := plan.Disabled.ValueBool(); disable != webhook.Disabled {
		webhook, err = r.client.SetWebhookDisabled(ctx, id, disable)
		if err != nil {
			addHubError(&resp.Diagnostics, "Unable to enable or disable the webhook "+id, err)
			return
		}
	}
	setWebhook(ctx, &plan, webhook, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state webhookModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	err := r.client.DeleteWebhook(ctx, state.ID.ValueString())
	if err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to delete the webhook "+state.ID.ValueString(), err)
	}
}

func (r *webhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
