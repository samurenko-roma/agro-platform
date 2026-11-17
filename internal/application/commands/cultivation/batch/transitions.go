package batch

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/cultivation/aggregate/batch"
	cultivation "github.com/samurenkoroma/agro-platform/internal/domain/cultivation/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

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
			return nil, ErrBatchNotFound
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
