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

// AddStage
// @Summary Добавить этап в план выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AddStageCommand true "planId + stage"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.add_growing_plan_stage [post]
func (h *Handler) AddStage(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*AddStageCommand)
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

		plan, err := prov.GrowingPlans().GetByID(ctx, cmd.PlanID, orgID)
		if err != nil {
			return nil, err
		}
		if plan == nil {
			return nil, ErrGrowingPlanNotFound
		}
		if plan.ArchivedAt != nil {
			return nil, ErrGrowingPlanArchived
		}

		if err := plan.AddStage(cmd.Stage.toDomain()); err != nil {
			return nil, err
		}
		if err := prov.GrowingPlans().Save(ctx, plan); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(plan)
		return response.Id(plan.ID), nil
	})
}

// UpdateStage
// @Summary Обновить этап в плане выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateStageCommand true "planId + stage"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.add_growing_plan_stage [post]
func (h *Handler) UpdateStage(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*UpdateStageCommand)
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

		plan, err := prov.GrowingPlans().GetByID(ctx, cmd.PlanID, orgID)
		if err != nil {
			return nil, err
		}
		if plan == nil {
			return nil, ErrGrowingPlanNotFound
		}
		if plan.ArchivedAt != nil {
			return nil, ErrGrowingPlanArchived
		}

		if err := plan.UpdateStage(cmd.Stage.toDomain()); err != nil {
			return nil, err
		}
		if err := prov.GrowingPlans().Save(ctx, plan); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(plan)
		return response.Id(plan.ID), nil
	})
}

// RemoveStage — plan.RemoveStage(cmd.StageID)
// RemoveStage
// @Summary удалить этап в плане выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body RemoveStageCommand true "planId + stage"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.add_growing_plan_stage [post]
func (h *Handler) RemoveStage(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*RemoveStageCommand)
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

		plan, err := prov.GrowingPlans().GetByID(ctx, cmd.PlanID, orgID)
		if err != nil {
			return nil, err
		}
		if plan == nil {
			return nil, ErrGrowingPlanNotFound
		}
		if plan.ArchivedAt != nil {
			return nil, ErrGrowingPlanArchived
		}

		if err := plan.RemoveStage(cmd.StageID); err != nil {
			return nil, err
		}
		if err := prov.GrowingPlans().Save(ctx, plan); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(plan)
		return response.Id(plan.ID), nil
	})
}
