package growingplan

import (
	"context"
	"time"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	gp "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/growing_plan"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type Handler struct {
	uow uow.UnitOfWork
}

func NewHandler(uow uow.UnitOfWork) *Handler {
	return &Handler{uow: uow}
}

// Create
// @Summary Создать план выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCommand true "Параметры плана"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.gp.create [post]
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

// Update
// @Summary Обновить план выращивания (name/description)
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateCommand true "ID и новые поля"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.gp.update [post]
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
			return nil, cultivation.ErrGrowingPlanNotFound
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

// Archive
// @Summary Архивировать план выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ArchiveCommand true "ID плана"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.gp.archive [post]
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
			return nil, cultivation.ErrGrowingPlanNotFound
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

// AddStage
// @Summary Добавить этап в план выращивания
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body AddStageCommand true "planId + stage"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.gp.add_stage [post]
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
			return nil, cultivation.ErrGrowingPlanNotFound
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
// @Router /api/commands/cultivation.gp.update_stage [post]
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
			return nil, cultivation.ErrGrowingPlanNotFound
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
// @Router /api/commands/cultivation.gp.remove_stage [post]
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
			return nil, cultivation.ErrGrowingPlanNotFound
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
