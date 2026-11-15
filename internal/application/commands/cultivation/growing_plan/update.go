package growingplan

import (
	"context"
	"time"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Update
// @Summary Обновить план выращивания (name/description)
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateCommand true "ID и новые поля"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.update_growing_plan [post]
func (h *Handler) Update(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*UpdateCommand)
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
		if plan.ArchivedAt != nil {
			return nil, ErrGrowingPlanArchived
		}

		if cmd.Name != nil {
			if *cmd.Name == "" {
				return nil, ErrNameRequired
			}
			plan.Name = *cmd.Name
		}
		if cmd.Description != nil {
			plan.Description = cmd.Description
		}
		plan.UpdatedAt = time.Now()

		if err := prov.GrowingPlans().Save(ctx, plan); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(plan)
		return response.Id(plan.ID), nil
	})
}
