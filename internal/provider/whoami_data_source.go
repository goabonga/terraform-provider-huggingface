// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/goabonga/terraform-provider-huggingface/internal/client"
)

var (
	_ datasource.DataSource              = (*whoamiDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*whoamiDataSource)(nil)
)

// whoamiDataSource is the huggingface_whoami data source: the owner of the
// token of the provider.
type whoamiDataSource struct {
	client *client.Client
}

// whoamiModel is the state of the data source.
type whoamiModel struct {
	ID        types.String     `tfsdk:"id"`
	Name      types.String     `tfsdk:"name"`
	Fullname  types.String     `tfsdk:"fullname"`
	Type      types.String     `tfsdk:"type"`
	Orgs      []whoamiOrgModel `tfsdk:"orgs"`
	TokenName types.String     `tfsdk:"token_name"`
	TokenRole types.String     `tfsdk:"token_role"`
}

// whoamiOrgModel is an organization of the state.
type whoamiOrgModel struct {
	Name     types.String `tfsdk:"name"`
	Fullname types.String `tfsdk:"fullname"`
	Role     types.String `tfsdk:"role"`
}

// NewWhoamiDataSource returns the huggingface_whoami data source.
func NewWhoamiDataSource() datasource.DataSource {
	return &whoamiDataSource{}
}

func (d *whoamiDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_whoami"
}

func (d *whoamiDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The user or the organization that owns the access token of the provider, " +
			"and the organizations it belongs to.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the owner of the token on the Hub.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Name of the owner of the token: the namespace of its repositories.",
				Computed:    true,
			},
			"fullname": schema.StringAttribute{
				Description: "Display name of the owner of the token.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Description: "Kind of owner: `user` or `org`.",
				Computed:    true,
			},
			"orgs": schema.ListNestedAttribute{
				Description: "Organizations the owner of the token belongs to.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "Name of the organization: the namespace of its repositories.",
							Computed:    true,
						},
						"fullname": schema.StringAttribute{
							Description: "Display name of the organization.",
							Computed:    true,
						},
						"role": schema.StringAttribute{
							Description: "Role of the owner of the token in the organization.",
							Computed:    true,
						},
					},
				},
			},
			"token_name": schema.StringAttribute{
				Description: "Name given to the access token.",
				Computed:    true,
			},
			"token_role": schema.StringAttribute{
				Description: "Role of the access token, such as `read`, `write` or `fineGrained`.",
				Computed:    true,
			},
		},
	}
}

func (d *whoamiDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	hub, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data",
			fmt.Sprintf("Got %T instead of the client of the Hub. This is a bug of the provider: "+
				"please report it.", req.ProviderData))
		return
	}
	d.client = hub
}

func (d *whoamiDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	who, err := d.client.WhoAmI(ctx)
	if err != nil {
		summary, detail := whoamiError(err)
		resp.Diagnostics.AddError(summary, detail)
		return
	}
	state := whoamiModel{
		ID:        types.StringValue(who.ID),
		Name:      types.StringValue(who.Name),
		Fullname:  types.StringValue(who.Fullname),
		Type:      types.StringValue(who.Type),
		Orgs:      make([]whoamiOrgModel, 0, len(who.Orgs)),
		TokenName: types.StringValue(who.Auth.AccessToken.DisplayName),
		TokenRole: types.StringValue(who.Auth.AccessToken.Role),
	}
	for _, org := range who.Orgs {
		state.Orgs = append(state.Orgs, whoamiOrgModel{
			Name:     types.StringValue(org.Name),
			Fullname: types.StringValue(org.Fullname),
			Role:     types.StringValue(org.RoleInOrg),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// whoamiError says what failed and what to do about it.
func whoamiError(err error) (summary, detail string) {
	var failure *client.Error
	switch {
	case errors.Is(err, client.ErrNoToken):
		return "Missing token",
			"huggingface_whoami describes the owner of an access token, and the provider has none. " +
				"Set the token attribute of the provider or the HF_TOKEN environment variable."
	case errors.As(err, &failure) && failure.StatusCode == http.StatusUnauthorized:
		return "Invalid token",
			"The Hub rejected the access token of the provider (" + err.Error() + "). " +
				"Check the token attribute of the provider or the HF_TOKEN environment variable."
	default:
		return "Unable to read the owner of the token", err.Error()
	}
}
