// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"net/netip"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ resource.Resource                = (*organizationNetworkSecurityResource)(nil)
	_ resource.ResourceWithConfigure   = (*organizationNetworkSecurityResource)(nil)
	_ resource.ResourceWithImportState = (*organizationNetworkSecurityResource)(nil)
)

// organizationNetworkSecurityResource is the
// huggingface_organization_network_security resource: the network
// security settings of an organization.
type organizationNetworkSecurityResource struct {
	client *client.Client
}

// organizationNetworkSecurityModel is the state of the resource and of the
// data source.
type organizationNetworkSecurityModel struct {
	ID                       types.String `tfsdk:"id"`
	Organization             types.String `tfsdk:"organization"`
	EnforceAuth              types.Bool   `tfsdk:"enforce_auth"`
	EnforceIPRestriction     types.Bool   `tfsdk:"enforce_ip_restriction"`
	HighRateLimits           types.Bool   `tfsdk:"high_rate_limits"`
	IPRanges                 types.Set    `tfsdk:"ip_ranges"`
	KeepReposMetadataVisible types.Bool   `tfsdk:"keep_repos_metadata_visible"`
}

// set writes what the Hub says of the settings into the model.
func (m *organizationNetworkSecurityModel) set(ctx context.Context, org string, settings *client.NetworkSecurity, diags *diag.Diagnostics) {
	m.ID = types.StringValue(org)
	m.Organization = types.StringValue(org)
	m.EnforceAuth = types.BoolValue(settings.EnforceAuth)
	m.EnforceIPRestriction = types.BoolValue(settings.EnforceIPRestriction)
	m.HighRateLimits = types.BoolValue(settings.HighRateLimits)
	m.KeepReposMetadataVisible = types.BoolValue(settings.KeepReposMetadataVisible)
	ranges, d := types.SetValueFrom(ctx, types.StringType, append([]string{}, settings.IPRanges...))
	diags.Append(d...)
	m.IPRanges = ranges
}

// settings returns the settings of the model.
func (m *organizationNetworkSecurityModel) settings(ctx context.Context, diags *diag.Diagnostics) client.NetworkSecurity {
	settings := client.NetworkSecurity{
		EnforceAuth: m.EnforceAuth.ValueBool(), EnforceIPRestriction: m.EnforceIPRestriction.ValueBool(),
		HighRateLimits: m.HighRateLimits.ValueBool(), KeepReposMetadataVisible: m.KeepReposMetadataVisible.ValueBool(),
		IPRanges: []string{},
	}
	diags.Append(m.IPRanges.ElementsAs(ctx, &settings.IPRanges, false)...)
	return settings
}

// cidrValidator checks a CIDR range, IPv4 or IPv6.
type cidrValidator struct{}

func (cidrValidator) Description(context.Context) string {
	return "must be a CIDR range, such as 192.0.2.0/24 or 2001:db8::/32"
}

func (v cidrValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v cidrValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := netip.ParsePrefix(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Attribute Value",
			"\""+req.ConfigValue.ValueString()+"\" "+v.Description(ctx)+".")
	}
}

// NewOrganizationNetworkSecurityResource returns the
// huggingface_organization_network_security resource.
func NewOrganizationNetworkSecurityResource() resource.Resource {
	return &organizationNetworkSecurityResource{}
}

func (r *organizationNetworkSecurityResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_network_security"
}

func (r *organizationNetworkSecurityResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	off := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{
			Description: description + " Defaults to `false`.",
			Optional:    true,
			Computed:    true,
			Default:     booldefault.StaticBool(false),
		}
	}
	resp.Schema = schema.Schema{
		Description: "The network security settings of an organization: who reaches its " +
			"repositories, and from where. An organization has one set of them: declare the " +
			"resource once per organization. Removing it turns every setting off. These settings " +
			"need an Enterprise plan.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "Identifier of the resource: the name of the organization.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"organization": schema.StringAttribute{
				Description:   "Name of the organization.",
				Required:      true,
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"enforce_auth": off("Whether the requests to the repositories of the organization must be authenticated."),
			"enforce_ip_restriction": off("Whether the repositories of the organization are only " +
				"reached from the addresses of `ip_ranges`."),
			"high_rate_limits": off("Whether the addresses of `ip_ranges` get higher rate limits."),
			"ip_ranges": schema.SetAttribute{
				Description: "CIDR ranges of the addresses of the organization, IPv4 or IPv6, such as " +
					"`192.0.2.0/24`. Defaults to none.",
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Default:     setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
				Validators:  []validator.Set{setvalidator.ValueStringsAre(cidrValidator{})},
			},
			"keep_repos_metadata_visible": off("Whether the metadata of the repositories stays " +
				"visible to the requests the other settings refuse."),
		},
	}
}

func (r *organizationNetworkSecurityResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = hubClient(req.ProviderData, &resp.Diagnostics)
}

// write sends the settings of the plan and completes it.
func (r *organizationNetworkSecurityResource) write(ctx context.Context, plan *organizationNetworkSecurityModel, diags *diag.Diagnostics) {
	settings := plan.settings(ctx, diags)
	if diags.HasError() {
		return
	}
	org := plan.Organization.ValueString()
	if err := r.client.SetNetworkSecurity(ctx, org, settings); err != nil {
		addHubError(diags, "Unable to write the network security settings of "+org, err)
		return
	}
	plan.ID = types.StringValue(org)
}

func (r *organizationNetworkSecurityResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan organizationNetworkSecurityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *organizationNetworkSecurityResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state organizationNetworkSecurityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org := state.Organization.ValueString()
	settings, err := r.client.GetNetworkSecurity(ctx, org)
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addHubError(&resp.Diagnostics, "Unable to read the network security settings of "+org, err)
		return
	}
	state.set(ctx, org, settings, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *organizationNetworkSecurityResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan organizationNetworkSecurityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

// Delete turns every setting off: the settings themselves cannot be
// deleted.
func (r *organizationNetworkSecurityResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state organizationNetworkSecurityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	org := state.Organization.ValueString()
	if err := r.client.SetNetworkSecurity(ctx, org, client.NetworkSecurity{}); err != nil && !client.IsNotFound(err) {
		addHubError(&resp.Diagnostics, "Unable to turn off the network security settings of "+org, err)
	}
}

func (r *organizationNetworkSecurityResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization"), req.ID)...)
}
