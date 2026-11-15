package growingplan

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Create
// @Summary Создать план выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCommand true "Параметры плана"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.create_growing_plan [post]
func (h *Handler) Create(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*CreateCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}

	orgId, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	return h.uow.Execute(ctx, providers.NewCultivationProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		prov, ok := provider.(cultivation.CultivationProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		plan, err := gp.New(orgId, cmd.CultivatedItemID, cmd.CultivatedVariantID, cmd.Name)
		if err != nil {
			return nil, err
		}
		plan.Description = cmd.Description

		if err := prov.GrowingPlans().Save(ctx, plan); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(plan)
		return response.Id(plan.ID), nil
	})
}
