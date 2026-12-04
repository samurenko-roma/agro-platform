package task_test

import (
	"context"
	"errors"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/application"
	task2 "github.com/samurenkoroma/agro-platform/internal/application/commands/operations/task"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/operations/aggregate/task"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

func TestEnsureOwnership_Worker_OwnTask_OK(t *testing.T) {
	userID := vo.NewID()
	ctx := context.WithValue(context.Background(), ctxkeys.OrgRole, organization.OrgRoleWorker)
	ctx = context.WithValue(ctx, ctxkeys.UserID, userID.String())

	task := &domain.Task{Assignment: &domain.Assignment{UserID: userID}}
	if err := task2.EnsureOwnership(ctx, task); err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}

func TestEnsureOwnership_Worker_OtherTask_Forbidden(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxkeys.OrgRole, organization.OrgRoleWorker)
	ctx = context.WithValue(ctx, ctxkeys.UserID, vo.NewID().String())

	task := &domain.Task{Assignment: &domain.Assignment{UserID: vo.NewID()}}
	if err := task2.EnsureOwnership(ctx, task); !errors.Is(err, application.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestEnsureOwnership_Agronom_OtherTask_OK(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxkeys.OrgRole, organization.OrgRoleAgronom)
	task := &domain.Task{Assignment: &domain.Assignment{UserID: vo.NewID()}}
	if err := task2.EnsureOwnership(ctx, task); err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}
