package authzcontracts

import "github.com/hedgehog-pm/authzed-codegen/pkg/authz"

var RolePermissions = authz.MustBind(
	ProjectPermissionCatalog(ProjectTagAssignable),
	ProjectRoleWildcardRelations(),
)
