package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v4"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource               = &personalAccessTokenResource{}
	_ resource.ResourceWithConfigure  = &personalAccessTokenResource{}
	_ resource.ResourceWithModifyPlan = &personalAccessTokenResource{}
)

// personalAccessTokenResource is the resource implementation.
type personalAccessTokenResource struct {
	client *forgejo.Client
}

// personalAccessTokenResourceModel maps the resource schema data.
// https://pkg.go.dev/codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v4#AccessToken
type personalAccessTokenResourceModel struct {
	User           types.String `tfsdk:"user"`
	ID             types.Int64  `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Token          types.String `tfsdk:"token"`
	TokenLastEight types.String `tfsdk:"token_last_eight"`
	Scopes         types.Set    `tfsdk:"scopes"`
	Repositories   types.Set    `tfsdk:"repositories"`
}

// from is a helper function to load an API struct into Terraform data model.
func (m *personalAccessTokenResourceModel) from(ctx context.Context, t *forgejo.AccessToken) (diags diag.Diagnostics) {
	if t == nil {
		return diags
	}

	m.ID = types.Int64Value(t.ID)
	m.Name = types.StringValue(t.Name)
	m.TokenLastEight = types.StringValue(t.TokenLastEight)

	var d diag.Diagnostics
	m.Scopes, d = types.SetValueFrom(ctx, types.StringType, t.Scopes)
	diags.Append(d...)

	// Repositories is omitted here, to maintain the user's configuration casing

	// Token intentionally omitted (API only returns it once during initial creation)

	return diags
}

// to is a helper function to save Terraform data model into an API struct.
func (m *personalAccessTokenResourceModel) to(ctx context.Context, o *forgejo.CreateAccessTokenOption) (diags diag.Diagnostics) {
	if o == nil {
		return diags
	}

	o.Name = m.Name.ValueString()

	scopes := make([]forgejo.AccessTokenScope, 0, len(m.Scopes.Elements()))
	d := m.Scopes.ElementsAs(ctx, &scopes, false)
	diags.Append(d...)

	o.Scopes = scopes

	// Omitted unless configured, as the token is then not limited to specific repositories
	if m.Repositories.IsNull() {
		return diags
	}

	var repositories []string
	d = m.Repositories.ElementsAs(ctx, &repositories, false)
	diags.Append(d...)

	for _, r := range repositories {
		owner, name, _ := strings.Cut(r, "/")
		o.Repositories = append(o.Repositories, forgejo.RepoTargetOption{
			Owner: owner,
			Name:  name,
		})
	}

	return diags
}

// Metadata returns the resource type name.
func (r *personalAccessTokenResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_personal_access_token"
}

// Schema defines the schema for the resource.
func (r *personalAccessTokenResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Forgejo personal access token resource.

**Note**: Due to an upstream limitation, one cannot create access tokens when authorized with access tokens. Use basic-auth instead.`,

		Attributes: map[string]schema.Attribute{
			"user": schema.StringAttribute{
				Description: "Name of the user. Changing this forces a new resource to be created.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the personal access token. Changing this forces a new resource to be created.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"scopes": schema.SetAttribute{
				Description: "Scopes of the personal access token. Changing this forces a new resource to be created.",
				Required:    true,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.Any(
						setvalidator.All(
							setvalidator.ValueStringsAre(
								stringvalidator.OneOf(
									"all",
								),
							),
							setvalidator.SizeAtMost(1),
						),
						setvalidator.ValueStringsAre(
							stringvalidator.OneOf(
								"public-only",
								"sudo",
								"read:activitypub",
								"write:activitypub",
								"read:admin",
								"write:admin",
								"read:issue",
								"write:issue",
								"read:misc",
								"write:misc",
								"read:notification",
								"write:notification",
								"read:organization",
								"write:organization",
								"read:package",
								"write:package",
								"read:repository",
								"write:repository",
								"read:user",
								"write:user",
							),
						),
					),
				},
			},
			"repositories": schema.SetAttribute{
				MarkdownDescription: "Repositories the personal access token is limited to, in the format `owner/name`. Public repositories remain readable. Can only be combined with the `read:repository`, `write:repository`, `read:issue` and `write:issue` scopes. Requires Forgejo 15 or later. If omitted, the token can access all repositories the user can access. Changing this forces a new resource to be created.",
				Optional:            true,
				ElementType:         types.StringType,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					// Forgejo does not limit the token if the list is empty
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(
						stringvalidator.RegexMatches(
							regexp.MustCompile("^[^/]+/[^/]+$"),
							"must be in the format 'owner/name'",
						),
					),
				},
			},
			"id": schema.Int64Attribute{
				Description: "Numeric identifier of the personal access token.",
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"token": schema.StringAttribute{
				Description: "The personal access token.",
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"token_last_eight": schema.StringAttribute{
				Description: "Last eight characters of the personal access token.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *personalAccessTokenResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*forgejo.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf(
				"Expected *forgejo.Client, got: %T. Please report this issue to the provider developers.",
				req.ProviderData,
			),
		)

		return
	}

	r.client = client
}

// ModifyPlan reports servers that can not limit tokens to repositories. They ignore the
// repositories and would create an unlimited token, after deleting the one it replaces.
func (r *personalAccessTokenResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Nothing to check if the resource is destroyed or the provider has not been configured.
	if req.Plan.Raw.IsNull() || r.client == nil {
		return
	}

	var repositories types.Set

	diags := req.Plan.GetAttribute(ctx, path.Root("repositories"), &repositories)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() || repositories.IsNull() {
		return
	}

	err := r.client.CheckServerVersionConstraint(">= 15.0.0")
	if err != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("repositories"),
			"Unable to limit personal access token to repositories",
			fmt.Sprintf("Forgejo 15 or later is required: %s", err),
		)
	}
}

// Create creates the resource and sets the initial Terraform state.
func (r *personalAccessTokenResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer un(trace(ctx, "Create personal access token resource"))

	var data personalAccessTokenResourceModel

	// Read Terraform plan data into model
	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Create personal access token", map[string]any{
		"user":         data.User.ValueString(),
		"name":         data.Name.ValueString(),
		"scopes":       data.Scopes,
		"repositories": data.Repositories,
	})

	// Generate API request body from plan
	opts := forgejo.CreateAccessTokenOption{}
	diags = data.to(ctx, &opts)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Use Forgejo client to create new personal access token
	token, res, err := r.client.CreateAccessToken(
		data.User.ValueString(),
		opts,
	)
	if err != nil {
		var msg string
		if res == nil {
			msg = fmt.Sprintf("Unknown error with nil response: %s", err)
		} else {
			tflog.Error(ctx, "Error", map[string]any{
				"status": res.Status,
			})

			switch res.StatusCode {
			case 400:
				msg = fmt.Sprintf(
					"Bad request: %s",
					err,
				)
			case 401:
				msg = fmt.Sprintf(
					"Authentication method not allowed, use basic-auth: %s",
					err,
				)
			case 403:
				msg = fmt.Sprintf(
					"Personal access token for user %s forbidden: %s",
					data.User.String(),
					err,
				)
			case 404:
				msg = fmt.Sprintf(
					"Personal access token for user %s not found: %s",
					data.User.String(),
					err,
				)
			default:
				msg = fmt.Sprintf(
					"Unknown error (status %d): %s",
					res.StatusCode,
					err,
				)
			}
		}
		resp.Diagnostics.AddError("Unable to create personal access token", msg)

		return
	}

	// Map response body to model
	diags = data.from(ctx, token)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The actual token is only returned once during initial creation
	data.Token = types.StringValue(token.Token)

	// Save data into Terraform state
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

// Read refreshes the Terraform state with the latest data.
func (r *personalAccessTokenResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	defer un(trace(ctx, "Read personal access token resource"))

	var data personalAccessTokenResourceModel

	// Read Terraform prior state data into the model
	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Use Forgejo client to get personal access token
	// SDK offers no token lookup at all; list-then-filter is the only option
	token, diags := getPersonalAccessToken(
		ctx,
		r.client,
		data.User.ValueString(),
		data.Name.ValueString(),
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Map response body to model
	diags = data.from(ctx, token)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Save data into Terraform state
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *personalAccessTokenResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	defer un(trace(ctx, "Update personal access token resource"))

	/*
	 * Personal access tokens can not be updated in-place. All writable attributes have
	 * 'RequiresReplace' plan modifier set.
	 */
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *personalAccessTokenResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	defer un(trace(ctx, "Delete personal access token resource"))

	var data personalAccessTokenResourceModel

	// Read Terraform prior state data into the model
	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Delete personal access token", map[string]any{
		"user": data.User.ValueString(),
		"name": data.Name.ValueString(),
	})

	// Use Forgejo client to delete existing personal access token
	res, err := r.client.DeleteAccessTokenByID(
		ctx,
		data.User.ValueString(),
		data.ID.ValueInt64(),
	)
	if err == nil {
		return
	}

	var msg string
	// The SDK returns a zero-value Response (nil embedded *http.Response) on
	// transport errors, so check the embedded pointer instead of res itself.
	if res.Response == nil {
		msg = fmt.Sprintf("Unknown error with nil response: %s", err)
	} else {
		tflog.Error(ctx, "Error", map[string]any{
			"status": res.Status,
		})

		switch res.StatusCode {
		case 403:
			msg = fmt.Sprintf(
				"Personal access token with user %s and ID %d forbidden: %s",
				data.User.String(),
				data.ID.ValueInt64(),
				err,
			)
		case 404:
			msg = fmt.Sprintf(
				"Personal access token with user %s and ID %d not found: %s",
				data.User.String(),
				data.ID.ValueInt64(),
				err,
			)
		case 422:
			msg = fmt.Sprintf("Input validation error: %s", err)
		default:
			msg = fmt.Sprintf(
				"Unknown error (status %d): %s",
				res.StatusCode,
				err,
			)
		}
	}
	resp.Diagnostics.AddError("Unable to delete personal access token", msg)
}

// NewpersonalAccessTokenResource is a helper function to simplify the provider implementation.
func NewPersonalAccessTokenResource() resource.Resource {
	return &personalAccessTokenResource{}
}
