package authz

import (
	"context"

	zed "github.com/hedgehog-pm/authzed-codegen/pkg/authz"
	"github.com/labstack/echo/v5"
)

func SubjectMiddleware(provider func(context.Context) zed.SubjectProvider) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			request := c.Request()
			ctx := request.Context()

			c.SetRequest(request.WithContext(zed.WithSubject(ctx, provider(ctx))))

			return next(c)
		}
	}
}
