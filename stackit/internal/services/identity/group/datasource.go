package group

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"

	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

var (
	_ datasource.DataSource = &groupDataSource{}
)

type DataSourceModel struct {
	Id             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	GroupId        types.String `tfsdk:"group_id"`
	DisplayName    types.String `tfsdk:"display_name"`
	Description    types.String `tfsdk:"description"`
	Origin         types.String `tfsdk:"origin"`
	CreatedAt      types.String `tfsdk:"created_at"`
	IsTopLevel     types.Bool   `tfsdk:"is_top_level"`
}

// NewGroupDataSource creates a new instance of the groupDataSource.
func NewGroupDataSource() datasource.DataSource {
	return &groupDataSource{}
}

// groupDataSource is the datasource implementation for identity groups.
type groupDataSource struct {
	client identity.DefaultAPI
}

// Configure initializes the groupDataSource with the provided provider data.
func (r *groupDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	_, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}

	r.client = clients.IdentityV1Client

	tflog.Info(ctx, "Identity Group client configured")
}

// Metadata provides metadata for the group datasource.
func (r *groupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_group"
}

// Schema defines the schema for the group data source.
func (r *groupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	descriptions := map[string]string{
		"id":              "Terraform's internal resource ID, structured as \"`organization_id`,`group_id`\".",
		"organization_id": "STACKIT Organization ID to which the group is associated.",
		"group_id":        "The internal UUID of the group to look up.",
		"display_name":    "Display name of the group.",
		"description":     "Description of the group's purpose.",
		"origin":          "The system of origin for the resource.",
		"created_at":      "Timestamp of the creation date.",
		"is_top_level":    "If it is `true`, the group is the parent group and if it is `false`, the group is a child group.",
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Gets details about a STACKIT Identity group in an organization.",
		Description:         "Gets details about a STACKIT Identity group in an organization.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: descriptions["id"],
				Computed:    true,
			},
			"organization_id": schema.StringAttribute{
				Description: descriptions["organization_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"group_id": schema.StringAttribute{
				Description: descriptions["group_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"display_name": schema.StringAttribute{
				Description: descriptions["display_name"],
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: descriptions["description"],
				Computed:    true,
			},
			"origin": schema.StringAttribute{
				Description: descriptions["origin"],
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: descriptions["created_at"],
				Computed:    true,
			},
			"is_top_level": schema.BoolAttribute{
				Description: descriptions["is_top_level"],
				Computed:    true,
			},
		},
	}
}

// Read reads the group from the API and updates the state.
func (r *groupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) { // nolint:gocritic // function signature required by Terraform
	var model DataSourceModel
	diags := req.Config.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)
	orgId := model.OrganizationId.ValueString()
	groupId := model.GroupId.ValueString()
	groupResp, err := r.client.GetGroup(ctx, orgId, groupId).Execute()
	if err != nil {
		utils.LogError(
			ctx,
			&resp.Diagnostics,
			err,
			"Reading identity group",
			fmt.Sprintf("Failed to read group %q in organization %q.", groupId, orgId),
			map[int]string{
				http.StatusNotFound: "Group not found or forbidden access.",
			},
		)
		resp.State.RemoveResource(ctx)

		return
	}

	ctx = core.LogResponse(ctx)

	if err = mapGroupDataSourceFields(groupResp, &model); err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading identity group", fmt.Sprintf("Error processing API response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, &model)
	resp.Diagnostics.Append(diags...)
}

func mapGroupDataSourceFields(resp *identity.Group, model *DataSourceModel) error {
	if resp == nil {
		return fmt.Errorf("response input is nil")
	}
	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	orgId := model.OrganizationId.ValueString()
	groupId := model.GroupId.ValueString()

	model.Id = types.StringValue(fmt.Sprintf("%s%s%s", orgId, core.Separator, groupId))
	model.GroupId = types.StringValue(groupId)
	model.DisplayName = types.StringValue(resp.DisplayName)
	model.Description = types.StringValue(resp.Description)
	model.Origin = types.StringValue(string(resp.Origin))
	model.CreatedAt = types.StringValue(resp.CreatedAt)
	model.IsTopLevel = types.BoolValue(resp.IsTopLevel)

	return nil
}
