package http_test

import (
	"context"
	"errors"
	"testing"

	"github.com/samurenkoroma/agro-platform/internal/application"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	httplayer "github.com/samurenkoroma/agro-platform/internal/interfaces/http"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
)

func TestRoleGuard_Owner_Allowed(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxkeys.OrgRole, organization.OrgRoleOwner)
	handler := httplayer.RoleGuard("catalog.cultivated.create_item",
		func(ctx context.Context, cmd any) (any, error) { return "ok", nil })

	_, err := handler(ctx, nil)
	if err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}

func TestRoleGuard_Viewer_Forbidden(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxkeys.OrgRole, organization.OrgRoleViewer)
	handler := httplayer.RoleGuard("catalog.cultivated.create_item",
		func(ctx context.Context, cmd any) (any, error) { return "ok", nil })

	_, err := handler(ctx, nil)
	if !errors.Is(err, application.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestRoleGuard_Worker_CanCompleteBatch(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxkeys.OrgRole, organization.OrgRoleWorker)
	handler := httplayer.RoleGuard("cultivation.batch.complete",
		func(ctx context.Context, cmd any) (any, error) { return "ok", nil })

	_, err := handler(ctx, nil)
	if err != nil {
		t.Fatalf("worker should complete batch, got %v", err)
	}
}
