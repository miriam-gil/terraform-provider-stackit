package users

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
	_ datasource.DataSource = &usersDataSource{}
)

type UserItem struct {
	UserId      types.String `tfsdk:"id"`
	Email       types.String `tfsdk:"email"`
	DisplayName types.String `tfsdk:"display_name"`
	Origin      types.String `tfsdk:"origin"`
	CreatedAt   types.String `tfsdk:"created_at"`
}

type Model struct {
	Id             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	DisplayName    types.String `tfsdk:"display_name"`
	SortAscending  types.Bool   `tfsdk:"sort_ascending"`
	Items          []UserItem   `tfsdk:"items"`
	TotalSize      types.Int64  `tfsdk:"total_size"`
}

func NewUsersDataSource() datasource.DataSource {
	return &usersDataSource{}
}

type usersDataSource struct {
	client identity.DefaultAPI
}

func (r *usersDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	_, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}
	r.client = clients.IdentityV1Client
	tflog.Info(ctx, "Identity Users (plural) client configured")
}

func (r *usersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_users"
}

func (r *usersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	descriptions := map[string]string{
		"id":              "Terraform's internal resource ID, structured as \"`organization_id`\".",
		"organization_id": "STACKIT Organization ID.",
		"display_name":    "Optional filter to list users by display name.",
		"sort_ascending":  "If set to `true`, users are sorted in ascending lexicographical order by display name. Defaults to `false` (descending).",
		"total_size":      "Number of listed users",
		"items":           "The list of identity users matching the provided filters.",
		"item_id":         "The internal UUID of the user.",
		"item_email":      "Email address of the user.",
		"item_origin":     "The system of origin for the resource.",
		"item_created_at": "Timestamp of the creation date.",
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists STACKIT Identity users in an organization, optionally filtered by display name.",
		Description:         "Lists STACKIT Identity users in an organization, optionally filtered by display name.",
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
						"email": schema.StringAttribute{
							Description: descriptions["item_email"],
							Computed:    true,
						},
						"display_name": schema.StringAttribute{
							Description: descriptions["item_display_name"],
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
					},
				},
			},
		},
	}
}

func (r *usersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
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
	var allUsers []identity.User
	for {
		listReq := r.client.ListUsers(ctx, orgId).PageSize(pageSize)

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

		listUsersResp, err := listReq.Execute()
		if err != nil {
			utils.LogError(
				ctx,
				&resp.Diagnostics,
				err,
				"Reading identity users",
				fmt.Sprintf("Failed to read users in organization %q.", orgId),
				map[int]string{},
			)
			resp.State.RemoveResource(ctx)

			return
		}

		ctx = core.LogResponse(ctx)

		if listUsersResp != nil {
			allUsers = append(allUsers, listUsersResp.Users...)
		}

		if listUsersResp == nil || !listUsersResp.HasNextPageToken() || listUsersResp.GetNextPageToken() == "" {
			break
		}

		pageToken = listUsersResp.GetNextPageToken()
	}

	err := mapUsersDataSourceFields(allUsers, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading identity users", fmt.Sprintf("Error processing API response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, &model)
	resp.Diagnostics.Append(diags...)
}

func mapUsersDataSourceFields(apiItems []identity.User, model *Model) error {
	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	totalSize := len(apiItems)
	items := make([]UserItem, totalSize)
	for i := range apiItems {
		item := UserItem{
			UserId:      types.StringValue(apiItems[i].Id),
			Email:       types.StringValue(apiItems[i].Email),
			DisplayName: types.StringValue(apiItems[i].DisplayName),
			Origin:      types.StringValue(string(apiItems[i].Origin)),
			CreatedAt:   types.StringValue(apiItems[i].CreatedAt),
		}

		items[i] = item
	}

	model.Id = model.OrganizationId
	model.TotalSize = types.Int64Value(int64(totalSize))
	model.Items = items

	return nil
}
