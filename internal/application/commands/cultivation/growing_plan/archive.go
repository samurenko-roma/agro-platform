package growingplan

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Archive
// @Summary Архивировать план выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ArchiveCommand true "ID плана"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.archive_growing_plan [post]
func (h *Handler) Archive(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*ArchiveCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}

	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	return h.uow.Execute(ctx, providers.NewCultivationProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		prov, ok := provider.(cultivation.CultivationProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		plan, err := prov.GrowingPlans().GetByID(ctx, cmd.ID, orgID)
		if err != nil {
			return nil, err
		}
		if plan == nil {
			return nil, ErrGrowingPlanNotFound
		}
		if err := plan.Archive(); err != nil {
			return nil, err
		}
		if err := prov.GrowingPlans().Save(ctx, plan); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(plan)
		return response.Id(plan.ID), nil
	})
}
