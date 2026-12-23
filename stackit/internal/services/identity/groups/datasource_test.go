package groups

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

func TestMapGroupsDataSourceFields(t *testing.T) {
	const (
		orgId     = "test-org-id"
		createdAt = "2026-12-23T11:31:31Z"
	)

	tests := []struct {
		description   string
		apiItems      []identity.Group
		initialModel  Model
		expectedModel Model
		isValid       bool
	}{
		{
			description: "map_multiple_groups",
			apiItems: []identity.Group{
				{
					Id:          "uuid-1",
					DisplayName: "group-a",
					Description: "Description A",
					Origin:      identity.ORIGIN_STACKIT,
					CreatedAt:   createdAt,
					IsTopLevel:  true,
				},
				{
					Id:          "uuid-2",
					DisplayName: "group-b",
					Description: "Description B",
					Origin:      identity.ORIGIN_SCIM,
					CreatedAt:   createdAt,
					IsTopLevel:  false,
				},
				{
					Id:          "uuid-3",
					DisplayName: "group-c",
					Description: "",
					Origin:      identity.ORIGIN_STACKIT,
					CreatedAt:   createdAt,
					IsTopLevel:  true,
				},
			},
			initialModel: Model{
				OrganizationId: types.StringValue(orgId),
				DisplayName:    types.StringNull(),
				SortAscending:  types.BoolNull(),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId),
				OrganizationId: types.StringValue(orgId),
				DisplayName:    types.StringNull(),
				SortAscending:  types.BoolNull(),
				TotalSize:      types.Int64Value(3),
				Items: []GroupItem{
					{
						GroupId:     types.StringValue("uuid-1"),
						DisplayName: types.StringValue("group-a"),
						Description: types.StringValue("Description A"),
						Origin:      types.StringValue(string(identity.ORIGIN_STACKIT)),
						CreatedAt:   types.StringValue(createdAt),
						IsTopLevel:  types.BoolValue(true),
					},
					{
						GroupId:     types.StringValue("uuid-2"),
						DisplayName: types.StringValue("group-b"),
						Description: types.StringValue("Description B"),
						Origin:      types.StringValue(string(identity.ORIGIN_SCIM)),
						CreatedAt:   types.StringValue(createdAt),
						IsTopLevel:  types.BoolValue(false),
					},
					{
						GroupId:     types.StringValue("uuid-3"),
						DisplayName: types.StringValue("group-c"),
						Description: types.StringValue(""),
						Origin:      types.StringValue(string(identity.ORIGIN_STACKIT)),
						CreatedAt:   types.StringValue(createdAt),
						IsTopLevel:  types.BoolValue(true),
					},
				},
			},
			isValid: true,
		},
		{
			description: "empty_api_items",
			apiItems:    []identity.Group{},
			initialModel: Model{
				OrganizationId: types.StringValue(orgId),
				DisplayName:    types.StringValue("non-existent"),
				SortAscending:  types.BoolValue(false),
			},
			expectedModel: Model{
				Id:             types.StringValue(orgId),
				OrganizationId: types.StringValue(orgId),
				DisplayName:    types.StringValue("non-existent"),
				SortAscending:  types.BoolValue(false),
				TotalSize:      types.Int64Value(0),
				Items:          []GroupItem{},
			},
			isValid: true,
		},
		{
			description:  "nil_model",
			apiItems:     []identity.Group{},
			initialModel: Model{},
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Parallel()

			var modelPtr *Model
			if tt.description != "nil_model" {
				modelCopy := tt.initialModel
				modelPtr = &modelCopy
			}

			err := mapGroupsDataSourceFields(tt.apiItems, modelPtr)

			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(
					*modelPtr,
					tt.expectedModel,
					cmp.AllowUnexported(types.String{}, types.Bool{}, types.Int64{}),
				)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
