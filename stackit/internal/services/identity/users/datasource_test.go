package users

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

func TestMapUsersDataSourceFields(t *testing.T) {
	const orgId = "test-org-id"

	tests := []struct {
		description   string
		apiItems      []identity.User
		initialModel  Model
		expectedModel Model
		isValid       bool
	}{
		{
			description: "map_multiple_users",
			apiItems: []identity.User{
				{
					Id:          "uuid-1",
					Email:       "alice@example.com",
					DisplayName: "Alice",
					Origin:      "idp",
					CreatedAt:   "2026-01-15T10:00:00Z",
				},
				{
					Id:          "uuid-2",
					Email:       "bob@example.com",
					DisplayName: "Bob",
					Origin:      "idp",
					CreatedAt:   "2026-01-16T11:30:00Z",
				},
				{
					Id:          "uuid-3",
					Email:       "charlie@stackit.cloud",
					DisplayName: "",
					Origin:      "",
					CreatedAt:   "",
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
				Items: []UserItem{
					{
						UserId:      types.StringValue("uuid-1"),
						Email:       types.StringValue("alice@example.com"),
						DisplayName: types.StringValue("Alice"),
						Origin:      types.StringValue("idp"),
						CreatedAt:   types.StringValue("2026-01-15T10:00:00Z"),
					},
					{
						UserId:      types.StringValue("uuid-2"),
						Email:       types.StringValue("bob@example.com"),
						DisplayName: types.StringValue("Bob"),
						Origin:      types.StringValue("idp"),
						CreatedAt:   types.StringValue("2026-01-16T11:30:00Z"),
					},
					{
						UserId:      types.StringValue("uuid-3"),
						Email:       types.StringValue("charlie@stackit.cloud"),
						DisplayName: types.StringValue(""),
						Origin:      types.StringValue(""),
						CreatedAt:   types.StringValue(""),
					},
				},
			},
			isValid: true,
		},
		{
			description: "empty_api_items",
			apiItems:    []identity.User{},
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
				Items:          []UserItem{},
			},
			isValid: true,
		},
		{
			description:  "nil_model",
			apiItems:     []identity.User{},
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

			err := mapUsersDataSourceFields(tt.apiItems, modelPtr)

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
