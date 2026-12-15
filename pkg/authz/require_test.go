package authz_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	zed "github.com/danhtran94/authzed-codegen/v2/pkg/authz"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/hedgehog-pm/authz-contracts/pkg/authz"
)

func TestRequire(t *testing.T) {
	technicalErr := errors.New("check failed")

	tests := []struct {
		name    string
		allowed bool
		err     error
		want    error
	}{
		{name: "allowed", allowed: true},
		{name: "denied", want: authz.ErrDenied},
		{name: "engine denied", err: zed.ErrPermissionDenied, want: authz.ErrDenied},
		{name: "technical error", err: technicalErr, want: technicalErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			check := func(ctx context.Context, input contracts.CheckSystemRoleTemplateManageInputs) (bool, error) {
				if !slices.Equal(input.User, []contracts.User{"42"}) {
					t.Fatalf("unexpected user input: %v", input.User)
				}

				if zed.GetConsistency(ctx) != zed.ConsistencyFullyConsistent {
					t.Fatal("expected fully consistent check")
				}

				return tt.allowed, tt.err
			}

			err := authz.Require(ctx, 42, check)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Require() error = %v, want %v", err, tt.want)
			}
		})
	}
}
