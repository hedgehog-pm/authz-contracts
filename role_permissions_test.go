package authzcontracts

import (
	"slices"
	"testing"
)

func TestRolePermissions(t *testing.T) {
	want := ProjectPermissionCatalog(ProjectTagAssignable)
	slices.Sort(want)

	if got := RolePermissions.Keys(); !slices.Equal(got, want) {
		t.Fatalf("role keys %v, want %v", got, want)
	}
}
