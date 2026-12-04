package http

import (
	"context"
	"slices"

	"github.com/samurenkoroma/agro-platform/internal/application"
	"github.com/samurenkoroma/agro-platform/internal/application/auth"
	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

// RoleGuard оборачивает handler: проверяет OrgRole из контекста
// против матрицы CommandRoles.
func RoleGuard(commandName string, next commands.Handler) commands.Handler {
	return func(ctx context.Context, cmd any) (any, error) {
		raw, ok := ctx.Value(ctxkeys.OrgRole).(organization.OrganizationRole)
		if !ok || raw == "" {
			return nil, application.ErrForbidden
		}

		allowed := auth.AllowedRoles(commandName)
		if slices.Contains(allowed, raw) {
			return next(ctx, cmd)
		}
		return nil, application.ErrForbidden
	}
}
