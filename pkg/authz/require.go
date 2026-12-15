package authz

import (
	"context"
	"strconv"

	zed "github.com/danhtran94/authzed-codegen/v2/pkg/authz"

	contracts "github.com/hedgehog-pm/authz-contracts"
)

var ErrDenied = zed.ErrPermissionDenied

func Require[I ~struct{ User []contracts.User }](
	ctx context.Context,
	userID int,
	check func(context.Context, I) (bool, error),
) error {
	ctx = zed.WithConsistency(ctx, zed.ConsistencyFullyConsistent)
	user := contracts.User(strconv.Itoa(userID))

	ok, err := check(ctx, I{User: user.ToList()})
	if err != nil {
		return err
	}

	if !ok {
		return ErrDenied
	}

	return nil
}
