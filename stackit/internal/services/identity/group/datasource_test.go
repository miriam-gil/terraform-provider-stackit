package group

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
)

func TestMapDataSourceFields(t *testing.T) {
	const (
		orgId     = "org-id-123"
		groupId   = "550e8400-e29b-41d4-a716-446655440000"
		createdAt = "2026-12-23T11:31:31Z"
	)

	tests := []struct {
		description   string
		input         *identity.Group
		initialModel  *DataSourceModel
		expectedModel DataSourceModel
		isValid       bool
	}{
		{
			description: "with_all_fields",
			input: &identity.Group{
				Id:          groupId,
				DisplayName: "example-group",
				Description: "example description",
				Origin:      identity.ORIGIN_STACKIT,
				CreatedAt:   createdAt,
				IsTopLevel:  true,
			},
			initialModel: &DataSourceModel{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: DataSourceModel{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("example-group"),
				Description:    types.StringValue("example description"),
				Origin:         types.StringValue(string(identity.ORIGIN_STACKIT)),
				CreatedAt:      types.StringValue(createdAt),
				IsTopLevel:     types.BoolValue(true),
			},
			isValid: true,
		},
		{
			description: "empty_description_and_not_top_level",
			input: &identity.Group{
				Id:          groupId,
				DisplayName: "example-group",
				Description: "",
				Origin:      identity.ORIGIN_SCIM,
				CreatedAt:   createdAt,
				IsTopLevel:  false,
			},
			initialModel: &DataSourceModel{
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: DataSourceModel{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("example-group"),
				Description:    types.StringValue(""),
				Origin:         types.StringValue(string(identity.ORIGIN_SCIM)),
				CreatedAt:      types.StringValue(createdAt),
				IsTopLevel:     types.BoolValue(false),
			},
			isValid: true,
		},
		{
			description:  "nil_response",
			input:        nil,
			initialModel: &DataSourceModel{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description:  "nil_model",
			input:        &identity.Group{Id: groupId, DisplayName: "example-group"},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Parallel()

			err := mapGroupDataSourceFields(tt.input, tt.initialModel)

			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}

			if tt.isValid {
				diff := cmp.Diff(
					*tt.initialModel,
					tt.expectedModel,
					cmp.AllowUnexported(types.String{}, types.Bool{}),
				)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
