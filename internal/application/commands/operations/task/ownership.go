package task

import (
	"context"
	"errors"

	"github.com/samurenkoroma/agro-platform/internal/application"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	t "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/task"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

// ErrTaskNotOwned — worker пытается изменить чужую задачу.
var ErrTaskNotOwned = errors.New("forbidden: task belongs to another user")

// EnsureOwnership проверяет: если текущая роль — worker, то task.Assignment.UserID == current user.
// agronom/admin/owner/viewer — пропускаем (viewer не дойдёт до команд — RoleGuard).
func EnsureOwnership(ctx context.Context, task *t.Task) error {
	role, _ := ctx.Value(ctxkeys.OrgRole).(organization.OrganizationRole)
	if role != organization.OrgRoleWorker {
		return nil
	}
	userID, err := ctxkeys.UserIDFromCtx(ctx)
	if err != nil {
		return err
	}
	if task.Assignment == nil || task.Assignment.UserID != userID {
		return application.ErrForbidden
	}
	return nil
}
