package batch

import (
	"context"
	"time"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	spatial "github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type Handler struct{ uow uow.UnitOfWork }

func NewHandler(uow uow.UnitOfWork) *Handler { return &Handler{uow: uow} }

// Create
// @Summary Создать посев
// @Tags cultivation
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCommand true "Параметры посева"
// @Success 200 {object} response.SuccessResponse{data=response.IdResponse}
// @Router /api/commands/cultivation.batch.create [post]
func (h *Handler) Create(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*CreateCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	var startedAt *time.Time
	if cmd.StartedAt != nil {
		t := cmd.StartedAt.Time
		startedAt = &t
	}

	_, err = h.uow.Execute(ctx, providers.NewSpatialProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		sp, ok := provider.(spatial.SpatialProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}
		unit, err := sp.Units().GetByID(ctx, cmd.ProductionUnitID, orgID)
		if err != nil {
			return nil, err
		}
		if unit == nil {
			return nil, spatial.ErrPUNotFound
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}

	return h.uow.Execute(ctx, providers.NewCultivationProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		prov, ok := provider.(cultivation.CultivationProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		p, err := batch.New(orgID, cmd.ProductionUnitID, cmd.CultivatedItemID, cmd.CultivatedVariantID, cmd.PlanID, startedAt)
		if err != nil {
			return nil, err
		}

		if cmd.PlanID != nil {
			plan, err := prov.GrowingPlans().GetByID(ctx, *cmd.PlanID, orgID)
			if err != nil {
				return nil, err
			}
			if plan == nil {
				return nil, cultivation.ErrGrowingPlanNotFound
			}
			p.ApplyPlan(plan)
			// ExpectedHarvestAt — если plantedAt задан и план имеет duration
			if p.StartedAt != nil && plan.EstimatedDurationDays != nil {
				t := p.StartedAt.AddDate(0, 0, *plan.EstimatedDurationDays)
				p.ExpectedHarvestAt = &t
			}
		}

		if cmd.Spacing != nil {
			if err := p.SetSpacing(cmd.Spacing.toDomain()); err != nil {
				return nil, err
			}
		}
		if cmd.Quantity != nil {
			if err := p.SetQuantity(cmd.Quantity.SeedsCount, cmd.Quantity.SeedsWeightG,
				cmd.Quantity.Count, cmd.Quantity.AreaM2); err != nil {
				return nil, err
			}
		}

		_ = time.Now // избежать unused import, если понадобится

		if err := prov.Batches().Save(ctx, p); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(p)
		return response.Id(p.ID), nil
	})
}

// Harvest — → archived
// @Summary собрать урожай
// @Tags cultivation
// @Router /api/commands/cultivation.batch.harvest [post]
func (h *Handler) Harvest(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*HarvestCommand)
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
		b, err := prov.Batches().GetByID(ctx, cmd.ID, orgID)
		if err != nil {
			return nil, err
		}
		if b == nil {
			return nil, cultivation.ErrBatchNotFound
		}
		if err := b.Harvest(cmd.WeightKG, cmd.Count, cmd.Quality); err != nil {
			return nil, err
		}
		if err := prov.Batches().Save(ctx, b); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(b)
		return response.Id(b.ID), nil
	})

	// ... uow.Execute, GetByID, batch.Harvest, Save, RegisterAggregate
}

// Start — planned → growing
// @Summary Начать посев
// @Tags cultivation
// @Router /api/commands/cultivation.batch.start [post]
func (h *Handler) Start(ctx context.Context, payload any) (any, error) {
	return h.transition(ctx, payload, func(p *batch.Batch) error { return p.Start() })
}

// SetFruiting — growing → fruiting
// @Summary Плодоношение
// @Tags cultivation
// @Router /api/commands/cultivation.batch.set_fruiting [post]
func (h *Handler) SetFruiting(ctx context.Context, payload any) (any, error) {
	return h.transition(ctx, payload, func(p *batch.Batch) error { return p.SetFruiting() })
}

// StartHarvesting — → harvesting
// @Summary Начать сбор
// @Tags cultivation
// @Router /api/commands/cultivation.batch.start_harvesting [post]
func (h *Handler) StartHarvesting(ctx context.Context, payload any) (any, error) {
	return h.transition(ctx, payload, func(p *batch.Batch) error { return p.StartHarvesting() })
}

// Complete — → completed
// @Summary Завершить посев
// @Tags cultivation
// @Router /api/commands/cultivation.batch.complete [post]
func (h *Handler) Complete(ctx context.Context, payload any) (any, error) {
	return h.transition(ctx, payload, func(p *batch.Batch) error { return p.Complete() })
}

// Fail — → failed
// @Summary Отметить неудачу
// @Tags cultivation
// @Router /api/commands/cultivation.batch.fail [post]
func (h *Handler) Fail(ctx context.Context, payload any) (any, error) {
	return h.transition(ctx, payload, func(p *batch.Batch) error { return p.Fail() })
}

// Archive — → archived
// @Summary Архивировать посев
// @Tags cultivation
// @Router /api/commands/cultivation.batch.archive [post]
func (h *Handler) Archive(ctx context.Context, payload any) (any, error) {
	return h.transition(ctx, payload, func(p *batch.Batch) error { return p.Archive() })
}

func (h *Handler) transition(
	ctx context.Context, payload any,
	action func(p *batch.Batch) error,
) (any, error) {
	cmd, ok := payload.(*IDCommand)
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
		p, err := prov.Batches().GetByID(ctx, cmd.ID, orgID)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, cultivation.ErrBatchNotFound
		}
		if err := action(p); err != nil {
			return nil, err
		}
		if err := prov.Batches().Save(ctx, p); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(p)
		return response.Id(p.ID), nil
	})
}
