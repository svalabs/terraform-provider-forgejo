package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v4"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource              = &organizationLabelResource{}
	_ resource.ResourceWithConfigure = &organizationLabelResource{}
)

// organizationLabelResource is the resource implementation.
type organizationLabelResource struct {
	client *forgejo.Client
}

// organizationLabelResourceModel maps the resource schema data.
// https://pkg.go.dev/codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v4#Label
type organizationLabelResourceModel struct {
	Organization   types.String `tfsdk:"organization"`
	OrganizationID types.Int64  `tfsdk:"organization_id"`
	ID             types.Int64  `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Color          types.String `tfsdk:"color"`
	Description    types.String `tfsdk:"description"`
	Exclusive      types.Bool   `tfsdk:"exclusive"`
	IsArchived     types.Bool   `tfsdk:"is_archived"`
	URL            types.String `tfsdk:"url"`
	// Provider behavior flag, not sent to the API
	ArchiveOnDestroy types.Bool `tfsdk:"archive_on_destroy"`
}

// normalizeLabelColor strips a leading '#' and lowercases the color value.
func normalizeLabelColor(c string) string {
	return strings.ToLower(strings.TrimPrefix(c, "#"))
}

// from is a helper function to load an API struct into Terraform data model.
func (m *organizationLabelResourceModel) from(l *forgejo.Label) {
	if l == nil {
		return
	}

	m.ID = types.Int64Value(l.ID)
	m.Name = types.StringValue(l.Name)
	// Keep the user's color notation (with/without '#', casing) if semantically equal
	if m.Color.IsNull() || m.Color.IsUnknown() ||
		normalizeLabelColor(m.Color.ValueString()) != normalizeLabelColor(l.Color) {
		m.Color = types.StringValue(l.Color)
	}
	m.Description = types.StringValue(l.Description)
	m.Exclusive = types.BoolValue(l.Exclusive)
	m.IsArchived = types.BoolValue(l.IsArchived)
	m.URL = types.StringValue(l.URL)
}

// toCreate is a helper function to save Terraform data model into an API struct.
func (m *organizationLabelResourceModel) toCreate(o *forgejo.CreateLabelOption) {
	if o == nil {
		return
	}

	o.Name = m.Name.ValueString()
	o.Color = m.Color.ValueString()
	o.Description = m.Description.ValueString()
	o.Exclusive = m.Exclusive.ValueBool()
	o.IsArchived = m.IsArchived.ValueBool()
}

// toEdit is a helper function to save Terraform data model into an API struct.
func (m *organizationLabelResourceModel) toEdit(o *forgejo.EditLabelOption) {
	if o == nil {
		return
	}

	o.Name = m.Name.ValueStringPointer()
	o.Color = m.Color.ValueStringPointer()
	o.Description = m.Description.ValueStringPointer()
	o.Exclusive = m.Exclusive.ValueBoolPointer()
	o.IsArchived = m.IsArchived.ValueBoolPointer()
}

// Metadata returns the resource type name.
func (r *organizationLabelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_label"
}

// Schema defines the schema for the resource.
func (r *organizationLabelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `Forgejo organization label resource.

**Note**: The authenticated user must be a member of the managed organization(s) or have administrative privileges!`,

		Attributes: map[string]schema.Attribute{
			"organization": schema.StringAttribute{
				MarkdownDescription: "Name of the owning organization. Changing this forces a new resource to be created. **Note**: One of `organization` or `organization_id` must be specified.",
				Computed:            true,
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.Expressions{
						path.MatchRoot("organization_id"),
					}...),
				},
			},
			"organization_id": schema.Int64Attribute{
				MarkdownDescription: "Numeric identifier of the owning organization. Changing this forces a new resource to be created. **Note**: One of `organization` or `organization_id` must be specified.",
				Computed:            true,
				Optional:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.Int64{
					int64validator.ExactlyOneOf(path.Expressions{
						path.MatchRoot("organization"),
					}...),
				},
			},
			"id": schema.Int64Attribute{
				Description: "Numeric identifier of the label.",
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the label.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Color of the label as hex value, e.g. `#00aabb` or `00aabb`.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^#?[0-9a-fA-F]{6}$`),
						"must be a 6-digit hex color, optionally prefixed with '#'",
					),
				},
			},
			"description": schema.StringAttribute{
				Description: "Description of the label.",
				Computed:    true,
				Optional:    true,
				Default:     stringdefault.StaticString(""),
			},
			"exclusive": schema.BoolAttribute{
				Description: "Whether the label is exclusive (scoped labels sharing the same scope prefix are mutually exclusive).",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"is_archived": schema.BoolAttribute{
				Description: "Whether the label is archived.",
				Computed:    true,
				Optional:    true,
				Default:     booldefault.StaticBool(false),
			},
			"url": schema.StringAttribute{
				Description: "API URL of the label.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"archive_on_destroy": schema.BoolAttribute{
				// Provider behavior flag
				Description: "Archive the label instead of delete?",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
		},
	}
}

// Configure adds the provider configured client to the resource.
func (r *organizationLabelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// Create creates the resource and sets the initial Terraform state.
func (r *organizationLabelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer un(trace(ctx, "Create organization label resource"))

	var data organizationLabelResourceModel

	// Read Terraform plan data into model
	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get organization name from ID if not provided
	if data.Organization.IsNull() || data.Organization.IsUnknown() {
		org, diags := getOrganizationByID(
			ctx,
			r.client,
			data.OrganizationID.ValueInt64(),
		)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		// Map response body to model
		data.Organization = types.StringValue(org.UserName)
	} else {
		// Clear organization ID if name is provided
		data.OrganizationID = types.Int64Value(0)
	}

	tflog.Info(ctx, "Create organization label", map[string]any{
		"organization": data.Organization.ValueString(),
		"name":         data.Name.ValueString(),
		"color":        data.Color.ValueString(),
		"description":  data.Description.ValueString(),
		"exclusive":    data.Exclusive.ValueBool(),
		"is_archived":  data.IsArchived.ValueBool(),
	})

	// Generate API request body from plan
	opts := forgejo.CreateLabelOption{}
	data.toCreate(&opts)

	// Validate API request body
	err := opts.Validate()
	if err != nil {
		resp.Diagnostics.AddError("Input validation error", err.Error())

		return
	}

	// Use Forgejo client to create new organization label
	label, res, err := r.client.CreateOrgLabel(
		data.Organization.ValueString(),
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
			case 404:
				msg = fmt.Sprintf(
					"Organization with name %s not found: %s",
					data.Organization.String(),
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
		resp.Diagnostics.AddError("Unable to create organization label", msg)

		return
	}

	// Forgejo ignores is_archived on organization label creation,
	// so archive the label with a follow-up edit if requested
	if data.IsArchived.ValueBool() && !label.IsArchived {
		tflog.Info(ctx, "Archive organization label", map[string]any{
			"organization": data.Organization.ValueString(),
			"id":           label.ID,
		})

		archived, res, err := r.client.EditOrgLabel(
			data.Organization.ValueString(),
			label.ID,
			forgejo.EditLabelOption{IsArchived: data.IsArchived.ValueBoolPointer()},
		)
		if err != nil {
			// Save the created label into state, so it is tracked (and
			// marked as tainted) instead of being left behind unmanaged
			data.from(label)
			resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)

			var msg string
			if res == nil {
				msg = fmt.Sprintf("Unknown error with nil response: %s", err)
			} else {
				tflog.Error(ctx, "Error", map[string]any{
					"status": res.Status,
				})

				msg = fmt.Sprintf(
					"Unknown error (status %d): %s",
					res.StatusCode,
					err,
				)
			}
			resp.Diagnostics.AddError("Unable to archive organization label", msg)

			return
		}
		label = archived
	}

	// Map response body to model
	data.from(label)

	// Save data into Terraform state
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

// Read refreshes the Terraform state with the latest data.
func (r *organizationLabelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	defer un(trace(ctx, "Read organization label resource"))

	var data organizationLabelResourceModel

	// Read Terraform prior state data into the model
	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Use Forgejo client to get organization label
	label, diags := r.getLabel(
		ctx,
		data.Organization.ValueString(),
		data.ID.ValueInt64(),
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Map response body to model
	data.from(label)

	// Save data into Terraform state
	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *organizationLabelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	defer un(trace(ctx, "Update organization label resource"))

	var (
		state organizationLabelResourceModel
		plan  organizationLabelResourceModel
	)

	// Read Terraform prior state data into the model
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read Terraform plan data into the model
	diags = req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Update organization label", map[string]any{
		"organization": state.Organization.ValueString(),
		"id":           state.ID.ValueInt64(),
		"name":         plan.Name.ValueString(),
		"color":        plan.Color.ValueString(),
		"description":  plan.Description.ValueString(),
		"exclusive":    plan.Exclusive.ValueBool(),
		"is_archived":  plan.IsArchived.ValueBool(),
	})

	// Generate API request body from plan
	opts := forgejo.EditLabelOption{}
	plan.toEdit(&opts)

	// Validate API request body
	err := opts.Validate()
	if err != nil {
		resp.Diagnostics.AddError("Input validation error", err.Error())

		return
	}

	// Use Forgejo client to update organization label
	label, res, err := r.client.EditOrgLabel(
		state.Organization.ValueString(),
		state.ID.ValueInt64(),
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
			case 404:
				msg = fmt.Sprintf(
					"Label with organization %s and id %d not found: %s",
					state.Organization.String(),
					state.ID.ValueInt64(),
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
		resp.Diagnostics.AddError("Unable to update organization label", msg)

		return
	}

	// Copy organization info to plan data
	plan.Organization = state.Organization
	plan.OrganizationID = state.OrganizationID

	// Map response body to model
	plan.from(label)

	// Save data into Terraform state
	diags = resp.State.Set(ctx, &plan)
	resp.Diagnostics.Append(diags...)
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *organizationLabelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	defer un(trace(ctx, "Delete organization label resource"))

	var data organizationLabelResourceModel

	// Read Terraform prior state data into the model
	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var (
		res *forgejo.Response
		err error
	)

	if data.ArchiveOnDestroy.ValueBool() {
		tflog.Info(ctx, "Archive organization label", map[string]any{
			"organization": data.Organization.ValueString(),
			"id":           data.ID.ValueInt64(),
		})

		opts := forgejo.EditLabelOption{
			IsArchived: new(true),
		}

		// Use Forgejo client to archive existing organization label
		_, res, err = r.client.EditOrgLabel(
			data.Organization.ValueString(),
			data.ID.ValueInt64(),
			opts,
		)
	} else {
		tflog.Info(ctx, "Delete organization label", map[string]any{
			"organization": data.Organization.ValueString(),
			"id":           data.ID.ValueInt64(),
		})

		// Use Forgejo client to delete existing organization label
		res, err = r.client.DeleteOrgLabel(
			data.Organization.ValueString(),
			data.ID.ValueInt64(),
		)
	}

	if err != nil {
		var msg string
		if res == nil {
			msg = fmt.Sprintf("Unknown error with nil response: %s", err)
		} else {
			tflog.Error(ctx, "Error", map[string]any{
				"status": res.Status,
			})

			switch res.StatusCode {
			case 404:
				msg = fmt.Sprintf(
					"Label with organization %s and id %d not found: %s",
					data.Organization.String(),
					data.ID.ValueInt64(),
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
		resp.Diagnostics.AddError("Unable to delete organization label", msg)

		return
	}
}

// NewOrganizationLabelResource is a helper function to simplify the provider implementation.
func NewOrganizationLabelResource() resource.Resource {
	return &organizationLabelResource{}
}

// getLabel returns the label with the given ID from the organization.
func (r *organizationLabelResource) getLabel(ctx context.Context, org string, id int64) (*forgejo.Label, diag.Diagnostics) {
	var diags diag.Diagnostics

	tflog.Info(ctx, "Read organization label", map[string]any{
		"org": org,
		"id":  id,
	})

	// Use Forgejo client to get organization label
	label, res, err := r.client.GetOrgLabel(org, id)
	if err == nil {
		return label, diags
	}

	// Handle errors
	var msg string
	if res == nil {
		msg = fmt.Sprintf("Unknown error with nil response: %s", err)
	} else {
		tflog.Error(ctx, "Error", map[string]any{
			"status": res.Status,
		})

		switch res.StatusCode {
		case 404:
			msg = fmt.Sprintf(
				"Label with organization '%s' and id %d not found: %s",
				org,
				id,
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
	diags.AddError("Unable to read organization label", msg)

	return nil, diags
}
