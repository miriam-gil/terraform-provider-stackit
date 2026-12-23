package group

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/types"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
)

func TestToCreatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *ResourceModel
		expected    identity.CreateGroupPayload
		isValid     bool
	}{
		{
			description: "default_values_null_description",
			input: &ResourceModel{
				DisplayName: types.StringValue("example-group"),
				Description: types.StringNull(),
			},
			expected: identity.CreateGroupPayload{
				DisplayName: "example-group",
				Description: nil,
			},
			isValid: true,
		},
		{
			description: "with_description",
			input: &ResourceModel{
				DisplayName: types.StringValue("example-group"),
				Description: types.StringValue("example description"),
			},
			expected: identity.CreateGroupPayload{
				DisplayName: "example-group",
				Description: new("example description"),
			},
			isValid: true,
		},
		{
			description: "with_empty_description",
			input: &ResourceModel{
				DisplayName: types.StringValue("example-group"),
				Description: types.StringValue(""),
			},
			expected: identity.CreateGroupPayload{
				DisplayName: "example-group",
				Description: new(""),
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Parallel()

		t.Run(tt.description, func(t *testing.T) {
			output, err := toCreatePayload(tt.input)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if tt.isValid {
				diff := cmp.Diff(output, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestToUpdatePayload(t *testing.T) {
	tests := []struct {
		description string
		input       *ResourceModel
		expected    identity.UpdateGroupPayload
		isValid     bool
	}{
		{
			description: "default_values_null_description",
			input: &ResourceModel{
				DisplayName: types.StringValue("updated-group"),
				Description: types.StringNull(),
			},
			expected: identity.UpdateGroupPayload{
				DisplayName: "updated-group",
				Description: nil,
			},
			isValid: true,
		},
		{
			description: "with_description",
			input: &ResourceModel{
				DisplayName: types.StringValue("updated-group"),
				Description: types.StringValue("updated description"),
			},
			expected: identity.UpdateGroupPayload{
				DisplayName: "updated-group",
				Description: new("updated description"),
			},
			isValid: true,
		},
		{
			description: "nil_model",
			input:       nil,
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Parallel()

			output, err := toUpdatePayload(tt.input)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if tt.isValid {
				diff := cmp.Diff(output, tt.expected)
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestMapCreateFields(t *testing.T) {
	const (
		orgId     = "org-id-123"
		groupId   = "550e8400-e29b-41d4-a716-446655440000"
		createdAt = "2026-12-23T11:31:31Z"
	)

	origin := identity.ORIGIN_STACKIT

	tests := []struct {
		description   string
		input         *identity.CreateGroupResponse
		initialModel  *ResourceModel
		expectedModel ResourceModel
		isValid       bool
	}{
		{
			description: "with_all_fields",
			input: &identity.CreateGroupResponse{
				Id:          new(groupId),
				DisplayName: new("example-group"),
				Description: new("example description"),
				Origin:      &origin,
				CreatedAt:   new(createdAt),
			},
			initialModel: &ResourceModel{
				OrganizationId: types.StringValue(orgId),
			},
			expectedModel: ResourceModel{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("example-group"),
				Description:    types.StringValue("example description"),
				Origin:         types.StringValue(string(origin)),
				CreatedAt:      types.StringValue(createdAt),
				UpdatedAt:      types.StringValue(createdAt),
				IsTopLevel:     types.BoolValue(true),
			},
			isValid: true,
		},
		{
			description: "nil_optional_fields",
			input: &identity.CreateGroupResponse{
				Id:          new(groupId),
				DisplayName: new("example-group"),
				Description: nil,
				Origin:      nil,
				CreatedAt:   nil,
			},
			initialModel: &ResourceModel{
				OrganizationId: types.StringValue(orgId),
			},
			expectedModel: ResourceModel{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("example-group"),
				Description:    types.StringNull(),
				Origin:         types.StringNull(),
				CreatedAt:      types.StringNull(),
				UpdatedAt:      types.StringNull(),
				IsTopLevel:     types.BoolValue(true),
			},
			isValid: true,
		},
		{
			description:  "nil_response",
			input:        nil,
			initialModel: &ResourceModel{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description: "nil_response_id",
			input: &identity.CreateGroupResponse{
				Id:          nil,
				DisplayName: new("example-group"),
			},
			initialModel: &ResourceModel{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description:  "nil_model",
			input:        &identity.CreateGroupResponse{Id: new(groupId)},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Parallel()

			err := mapCreateFields(tt.input, tt.initialModel)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if tt.isValid {
				diff := cmp.Diff(*tt.initialModel, tt.expectedModel, cmp.AllowUnexported(types.String{}, types.Bool{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestMapFields(t *testing.T) {
	const (
		orgId     = "org-id-123"
		groupId   = "550e8400-e29b-41d4-a716-446655440000"
		createdAt = "2026-12-23T11:31:31Z"
	)

	tests := []struct {
		description   string
		input         *identity.Group
		initialModel  *ResourceModel
		expectedModel ResourceModel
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
			initialModel: &ResourceModel{
				OrganizationId: types.StringValue(orgId),
			},
			expectedModel: ResourceModel{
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
			initialModel: &ResourceModel{
				OrganizationId: types.StringValue(orgId),
			},
			expectedModel: ResourceModel{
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
			initialModel: &ResourceModel{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description:  "nil_model",
			input:        &identity.Group{Id: groupId},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Parallel()

			err := mapFields(tt.input, tt.initialModel)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if tt.isValid {
				diff := cmp.Diff(*tt.initialModel, tt.expectedModel, cmp.AllowUnexported(types.String{}, types.Bool{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}

func TestMapUpdateFields(t *testing.T) {
	const (
		orgId     = "org-id-123"
		groupId   = "550e8400-e29b-41d4-a716-446655440000"
		createdAt = "2026-12-23T11:31:31Z"
		updatedAt = "2026-12-23T11:33:49Z"
	)

	tests := []struct {
		description   string
		input         *identity.UpdateGroupResponse
		initialModel  *ResourceModel
		expectedModel ResourceModel
		isValid       bool
	}{
		{
			description: "with_all_fields",
			input: &identity.UpdateGroupResponse{
				Id:          new(groupId),
				DisplayName: new("updated-group"),
				Description: new("updated description"),
				CreatedAt:   new(createdAt),
				UpdatedAt:   new(updatedAt),
			},
			initialModel: &ResourceModel{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: ResourceModel{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("updated-group"),
				Description:    types.StringValue("updated description"),
				CreatedAt:      types.StringValue(createdAt),
				UpdatedAt:      types.StringValue(updatedAt),
			},
			isValid: true,
		},
		{
			description: "nil_optional_fields",
			input: &identity.UpdateGroupResponse{
				Id:          new(groupId),
				DisplayName: new("updated-group"),
				Description: nil,
				CreatedAt:   nil,
				UpdatedAt:   nil,
			},
			initialModel: &ResourceModel{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
			},
			expectedModel: ResourceModel{
				Id:             types.StringValue(orgId + core.Separator + groupId),
				OrganizationId: types.StringValue(orgId),
				GroupId:        types.StringValue(groupId),
				DisplayName:    types.StringValue("updated-group"),
				Description:    types.StringNull(),
				CreatedAt:      types.StringNull(),
				UpdatedAt:      types.StringNull(),
			},
			isValid: true,
		},
		{
			description:  "nil_response",
			input:        nil,
			initialModel: &ResourceModel{OrganizationId: types.StringValue(orgId)},
			isValid:      false,
		},
		{
			description:  "nil_model",
			input:        &identity.UpdateGroupResponse{Id: new(groupId), DisplayName: new("updated-group")},
			initialModel: nil,
			isValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Parallel()

			err := mapUpdateFields(tt.input, tt.initialModel)
			if !tt.isValid && err == nil {
				t.Fatalf("Should have failed")
			}
			if tt.isValid && err != nil {
				t.Fatalf("Should not have failed: %v", err)
			}
			if tt.isValid {
				diff := cmp.Diff(*tt.initialModel, tt.expectedModel, cmp.AllowUnexported(types.String{}, types.Bool{}))
				if diff != "" {
					t.Fatalf("Data does not match: %s", diff)
				}
			}
		})
	}
}
