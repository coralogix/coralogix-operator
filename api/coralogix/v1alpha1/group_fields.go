// Copyright 2024 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v1alpha1

import (
	"context"
	"fmt"
	"strconv"

	"github.com/coralogix/coralogix-management-sdk/go/openapi/cxsdk"
)

// The handwritten parts of the generated Group kind: the spec fields that name members, a custom
// role, and a scope by reference. The beforeCreate and beforeUpdate hooks turn them into the user
// ids, the role, and the scope of the API.

// Members of the group.
type GroupMembers []Member

// GroupMembersPolicy says who owns the member list of the remote group.
// +kubebuilder:validation:Enum=managed;unmanaged
type GroupMembersPolicy string

const (
	// GroupMembersManaged makes spec.members the complete member list. The operator replaces the
	// remote members with it, so an omitted list removes every member. This is the default.
	GroupMembersManaged GroupMembersPolicy = "managed"
	// GroupMembersUnmanaged leaves the remote members alone, for a group whose members are kept in
	// the Coralogix UI or by another tool. spec.members must be empty.
	GroupMembersUnmanaged GroupMembersPolicy = "unmanaged"
)

// MembersUnmanaged reports whether the Group leaves its remote members alone.
func (g *Group) MembersUnmanaged() bool {
	return g.Spec.MembersPolicy != nil && *g.Spec.MembersPolicy == GroupMembersUnmanaged
}

// Deprecated: use customRole. Kept so Groups created against Helm chart 1.0
// (spec.customRoles) keep their role after CRD upgrade. The operator uses
// customRole when set, otherwise the first customRoles entry.
type GroupCustomRoles []GroupCustomRole

// User on Coralogix.
type Member struct {
	// User's name.
	UserName string `json:"userName"`
}

// Custom role applied to the group: a role of Coralogix by its id or name, such as a system role
// or a role made in the Coralogix UI, or a CustomRole custom resource.
// +kubebuilder:validation:XValidation:rule="has(self.backendRef) != has(self.resourceRef)",message="Exactly one of backendRef or resourceRef must be set"
type GroupCustomRole struct {
	// The role in Coralogix, by its numeric id or by its name. A name is looked up among the system
	// roles first, then among the custom roles of the team.
	// +optional
	BackendRef *NamedInt64BackendRef `json:"backendRef,omitempty"`

	// Reference to the custom role within the cluster.
	// +optional
	ResourceRef *ResourceRef `json:"resourceRef,omitempty"`
}

// Scope attached to the group: a scope of Coralogix by its id or display name, such as one made in
// the Coralogix UI, or a Scope custom resource.
// +kubebuilder:validation:XValidation:rule="has(self.backendRef) != has(self.resourceRef)",message="Exactly one of backendRef or resourceRef must be set"
type GroupScope struct {
	// The scope in Coralogix, by its id or by its display name.
	// +optional
	BackendRef *NamedBackendRef `json:"backendRef,omitempty"`

	// Scope reference.
	// +optional
	ResourceRef *ResourceRef `json:"resourceRef,omitempty"`
}

// Reference to a Coralogix resource within the cluster.
type ResourceRef struct {
	// Name of the resource (not id).
	Name string `json:"name"`

	// Kubernetes namespace.
	// +optional
	Namespace *string `json:"namespace,omitempty"`
}

func (g *Group) customRoleRef() *GroupCustomRole {
	if g.Spec.CustomRole != nil {
		return g.Spec.CustomRole
	}
	if len(g.Spec.CustomRoles) > 0 {
		return &g.Spec.CustomRoles[0]
	}
	return nil
}

// ExtractRoleId returns the remote id of the role that the Group names, or nil when the Group
// names no role. A role name is looked up with the SDK client set of lookup.
func (g *Group) ExtractRoleId(ctx context.Context, lookup *NameLookupContext) (*int64, error) {
	ref := g.customRoleRef()
	if ref == nil {
		return nil, nil
	}
	var backendID *int64
	var backendName *string
	if ref.BackendRef != nil {
		backendID, backendName = ref.BackendRef.ID, ref.BackendRef.Name
	}
	roleID, err := ResolveNamedNumericResourceID(ctx, g.Namespace, backendID, backendName, ref.ResourceRef, "CustomRole", "", "role", lookup, LookupRoleName, 64)
	if err != nil {
		return nil, fmt.Errorf("spec.customRole: %w", err)
	}
	return &roleID, nil
}

// ExtractScopeId returns the remote id of the scope that the Group names, or nil when the Group
// names no scope. A scope name is looked up with the SDK client set of lookup.
func (g *Group) ExtractScopeId(ctx context.Context, lookup *NameLookupContext) (*string, error) {
	if g.Spec.Scope == nil {
		return nil, nil
	}
	ref := NamedResourceIDRef{BackendRef: g.Spec.Scope.BackendRef, ResourceRef: g.Spec.Scope.ResourceRef}
	scopeID, err := ResolveNamedResourceID(ctx, g.Namespace, ref, "Scope", "", "scope", lookup, LookupScopeName)
	if err != nil {
		return nil, fmt.Errorf("spec.scope: %w", err)
	}
	return &scopeID, nil
}

// LookupRoleName resolves a role name: a system role, such as one that every team has, or a custom
// role of the team. A name that two roles share is an error, so the group never takes a role by
// chance.
func LookupRoleName(ctx context.Context, clientSet *cxsdk.ClientSet, name string) (string, error) {
	system, httpResponse, err := clientSet.CustomRoles().RoleManagementServiceListSystemRoles(ctx).Execute()
	if err != nil {
		return "", fmt.Errorf("list system roles: %w", cxsdk.NewAPIError(httpResponse, err))
	}
	var ids []int64
	if system != nil {
		for _, role := range system.Roles {
			if role.Name != nil && *role.Name == name && role.RoleId != nil {
				ids = append(ids, *role.RoleId)
			}
		}
	}
	custom, httpResponse, err := clientSet.CustomRoles().RoleManagementServiceListCustomRoles(ctx).Execute()
	if err != nil {
		return "", fmt.Errorf("list custom roles: %w", cxsdk.NewAPIError(httpResponse, err))
	}
	if custom != nil {
		for _, role := range custom.Roles {
			if role.Name != nil && *role.Name == name {
				ids = append(ids, role.RoleId)
			}
		}
	}
	switch len(ids) {
	case 0:
		return "", fmt.Errorf("role with name %q was not found", name)
	case 1:
		return strconv.FormatInt(ids[0], 10), nil
	default:
		return "", fmt.Errorf("%d roles have the name %q; name the role by backendRef.id", len(ids), name)
	}
}

// LookupScopeName resolves the display name of a scope of the team. A name that two scopes share is
// an error.
func LookupScopeName(ctx context.Context, clientSet *cxsdk.ClientSet, name string) (string, error) {
	response, httpResponse, err := clientSet.Scopes().ScopesServiceGetTeamScopes(ctx).Execute()
	if err != nil {
		return "", fmt.Errorf("list scopes: %w", cxsdk.NewAPIError(httpResponse, err))
	}
	var ids []string
	if response != nil {
		for _, scope := range response.Scopes {
			if scope.DisplayName == name {
				ids = append(ids, scope.Id)
			}
		}
	}
	switch len(ids) {
	case 0:
		return "", fmt.Errorf("scope with name %q was not found", name)
	case 1:
		return ids[0], nil
	default:
		return "", fmt.Errorf("%d scopes have the name %q; name the scope by backendRef.id", len(ids), name)
	}
}
