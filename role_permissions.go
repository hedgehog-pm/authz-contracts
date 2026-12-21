package authzcontracts

import (
	"context"
	"fmt"

	"github.com/hedgehog-pm/authzed-codegen/pkg/authz"
)

// RolePermissions binds editable project permissions to the switches on a role.
var RolePermissions = authz.NewRelationSet(map[PermissionProject]func(ProjectRole) authz.Relationship{
	ProjectTaskCreate:    ProjectRole.EnabledTaskCreate,
	ProjectTaskEdit:      ProjectRole.EnabledTaskEdit,
	ProjectTaskDelete:    ProjectRole.EnabledTaskDelete,
	ProjectBoardView:     ProjectRole.EnabledBoardView,
	ProjectBoardManage:   ProjectRole.EnabledBoardManage,
	ProjectModuleView:    ProjectRole.EnabledModuleView,
	ProjectModuleManage:  ProjectRole.EnabledModuleManage,
	ProjectWorklogView:   ProjectRole.EnabledWorklogView,
	ProjectWorklogCreate: ProjectRole.EnabledWorklogCreate,
	ProjectWorklogEdit:   ProjectRole.EnabledWorklogEdit,
	ProjectWorklogDelete: ProjectRole.EnabledWorklogDelete,
})

// Assignment uses the existing pair of numeric project and role IDs.
func (project Project) Assignment(role ProjectRole) ProjectAssignment {
	return ProjectAssignment(string(project) + "_" + string(role))
}

func (project Project) HasParticipant(ctx context.Context, user User) (bool, error) {
	rel := project.Participant(user)
	err := authz.GetEngine(ctx).CheckPermission(ctx, rel.Resource, authz.Permission(rel.Relation), rel.Subject.Type, []authz.ID{rel.Subject.ID})

	return authz.CheckResultFromError(err)
}

// PurgeWithAssignments also removes assignment nodes left empty after revocation.
func (role ProjectRole) PurgeWithAssignments(ctx context.Context) error {
	ctx = authz.WithConsistency(ctx, authz.ConsistencyFullyConsistent)

	assignments, err := authz.GetEngine(ctx).LookupResources(
		ctx,
		TypeProjectAssignment,
		authz.Permission(ProjectAssignmentRole),
		TypeProjectRole,
		[]authz.ID{authz.ID(role)},
	)
	if err != nil {
		return err
	}

	if len(assignments.Conditional) > 0 {
		return fmt.Errorf("cannot determine all assignments for role %s", role)
	}

	for _, id := range assignments.Definite {
		assignment := ProjectAssignment(id)
		if err := assignment.PurgeRelationsAsSubject(ctx); err != nil {
			return err
		}

		if err := assignment.PurgeRelations(ctx); err != nil {
			return err
		}
	}

	return role.PurgeRelations(ctx)
}
