package groups

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

var (
	_ datasource.DataSource = &groupsDataSource{}
)

// GroupItem represents a single identity group inside the list.
type GroupItem struct {
	GroupId     types.String `tfsdk:"id"`
	DisplayName types.String `tfsdk:"display_name"`
	Description types.String `tfsdk:"description"`
	Origin      types.String `tfsdk:"origin"`
	CreatedAt   types.String `tfsdk:"created_at"`
	IsTopLevel  types.Bool   `tfsdk:"is_top_level"`
}

// Model represents the Model for the plural data source.
type Model struct {
	Id             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	DisplayName    types.String `tfsdk:"display_name"`
	SortAscending  types.Bool   `tfsdk:"sort_ascending"`
	Items          []GroupItem  `tfsdk:"items"`
	TotalSize      types.Int64  `tfsdk:"total_size"`
}

func NewGroupsDataSource() datasource.DataSource {
	return &groupsDataSource{}
}

type groupsDataSource struct {
	client identity.DefaultAPI
}

func (r *groupsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	_, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}
	r.client = clients.IdentityV1Client
	tflog.Info(ctx, "Identity Groups (plural) client configured")
}

func (r *groupsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_groups"
}

func (r *groupsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	descriptions := map[string]string{
		"id":                "Terraform's internal resource ID, structured as \"`organization_id`\".",
		"organization_id":   "STACKIT Organization ID.",
		"display_name":      "Optional filter to list groups by display name.",
		"sort_ascending":    "If set to `true`, groups are sorted in ascending lexicographical order by display name. Defaults to `false` (descending).",
		"total_size":        "Number of listed groups",
		"items":             "The list of identity groups matching the provided filters.",
		"item_id":           "The internal UUID of the group.",
		"item_display_name": "Display name of the group.",
		"item_description":  "Description of the group.",
		"item_origin":       "The system of origin for the resource.",
		"item_created_at":   "Timestamp of the creation date.",
		"item_is_top_level": "If it is `true`, the group is the parent group and if it is `false`, the group is a child group.",
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists STACKIT Identity groups in an organization, optionally filtered by display name.",
		Description:         "Lists STACKIT Identity groups in an organization, optionally filtered by display name.",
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
			"display_name": schema.StringAttribute{
				Description: descriptions["display_name"],
				Optional:    true,
			},
			"sort_ascending": schema.BoolAttribute{
				Description: descriptions["sort_ascending"],
				Optional:    true,
			},
			"total_size": schema.Int64Attribute{
				Description: descriptions["total_size"],
				Computed:    true,
			},
			"items": schema.ListNestedAttribute{
				Description: descriptions["items"],
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: descriptions["item_id"],
							Computed:    true,
						},
						"display_name": schema.StringAttribute{
							Description: descriptions["item_display_name"],
							Computed:    true,
						},
						"description": schema.StringAttribute{
							Description: descriptions["item_description"],
							Computed:    true,
						},
						"origin": schema.StringAttribute{
							Description: descriptions["item_origin"],
							Computed:    true,
						},
						"created_at": schema.StringAttribute{
							Description: descriptions["item_created_at"],
							Computed:    true,
						},
						"is_top_level": schema.BoolAttribute{
							Description: descriptions["item_is_top_level"],
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (r *groupsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model Model
	diags := req.Config.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)
	orgId := model.OrganizationId.ValueString()

	const pageSize = 100
	var pageToken string
	var allGroups []identity.Group
	for {
		listReq := r.client.ListGroups(ctx, orgId).PageSize(pageSize)

		if !model.DisplayName.IsNull() && !model.DisplayName.IsUnknown() && model.DisplayName.ValueString() != "" {
			listReq = listReq.DisplayName(model.DisplayName.ValueString())
		}

		if !model.SortAscending.IsNull() && !model.SortAscending.IsUnknown() && model.SortAscending.ValueBool() {
			listReq = listReq.OrderBy("display_name asc")
		} else {
			listReq = listReq.OrderBy("display_name desc")
		}

		if pageToken != "" {
			listReq = listReq.PageToken(pageToken)
		}

		listGroupsResp, err := listReq.Execute()
		if err != nil {
			utils.LogError(
				ctx,
				&resp.Diagnostics,
				err,
				"Reading identity groups",
				fmt.Sprintf("Failed to read groups in organization %q.", orgId),
				map[int]string{},
			)
			resp.State.RemoveResource(ctx)

			return
		}

		ctx = core.LogResponse(ctx)

		if listGroupsResp != nil {
			allGroups = append(allGroups, listGroupsResp.Groups...)
		}

		if listGroupsResp == nil || !listGroupsResp.HasNextPageToken() || listGroupsResp.GetNextPageToken() == "" {
			break
		}

		pageToken = listGroupsResp.GetNextPageToken()
	}

	err := mapGroupsDataSourceFields(allGroups, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading identity groups", fmt.Sprintf("Error processing API response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, &model)
	resp.Diagnostics.Append(diags...)
}

func mapGroupsDataSourceFields(apiItems []identity.Group, model *Model) error {
	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	totalSize := len(apiItems)
	items := make([]GroupItem, totalSize)
	for i := range apiItems {
		item := GroupItem{
			GroupId:     types.StringValue(apiItems[i].Id),
			DisplayName: types.StringValue(apiItems[i].DisplayName),
			Description: types.StringValue(apiItems[i].Description),
			Origin:      types.StringValue(string(apiItems[i].Origin)),
			CreatedAt:   types.StringValue(apiItems[i].CreatedAt),
			IsTopLevel:  types.BoolValue(apiItems[i].IsTopLevel),
		}

		items[i] = item
	}

	model.Id = model.OrganizationId
	model.TotalSize = types.Int64Value(int64(totalSize))
	model.Items = items

	return nil
}
