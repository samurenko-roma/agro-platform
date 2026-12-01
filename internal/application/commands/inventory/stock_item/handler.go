package stockitem

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	inventory "github.com/samurenkoroma/agro-platform/internal/domain/inventory/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type Handler struct{ uow uow.UnitOfWork }

func NewHandler(uow uow.UnitOfWork) *Handler { return &Handler{uow: uow} }

// Create
// @Summary Создать позицию на складе
// @Tags inventory
// @Router /api/commands/inventory.create_stock_item [post]
func (h *Handler) Create(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*CreateCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.uow.Execute(ctx, providers.NewInventoryProvider, func(p repository.RepositoryProvider, exec uow.Execution) (any, error) {
		ip, ok := p.(inventory.InventoryProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}
		item, err := si.New(orgID, cmd.Name, cmd.Category, cmd.Kind, cmd.Quantity, cmd.Unit)
		if err != nil {
			return nil, err
		}
		item.SKU = cmd.SKU
		item.MinQuantity = cmd.MinQuantity
		item.UnitCost = cmd.UnitCost
		item.BatchNumber = cmd.BatchNumber
		item.ExpiryDate = cmd.ExpiryDate
		item.Location = cmd.Location
		item.SourceBillID = cmd.SourceBillID
		item.SourceBatchID = cmd.SourceBatchID
		item.Notes = cmd.Notes
		if err := ip.StockItems().Save(ctx, item); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(item)
		return response.Id(item.ID), nil
	})
}

func (h *Handler) transition(ctx context.Context, payload any, action func(*si.StockItem) error, id vo.ID) (any, error) {
	orgID, err := ctxkeys.OrgIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return h.uow.Execute(ctx, providers.NewInventoryProvider, func(p repository.RepositoryProvider, exec uow.Execution) (any, error) {
		ip, ok := p.(inventory.InventoryProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}
		item, err := ip.StockItems().GetByID(ctx, id, orgID)
		if err != nil {
			return nil, err
		}
		if item == nil {
			return nil, ErrStockItemNotFound
		}
		if err := action(item); err != nil {
			return nil, err
		}
		if err := ip.StockItems().Save(ctx, item); err != nil {
			return nil, err
		}
		exec.RegisterAggregate(item)
		return response.Id(item.ID), nil
	})
}

// Add
// @Summary Приход на склад
// @Tags inventory
// @Router /api/commands/inventory.add_stock [post]
func (h *Handler) Add(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*AddCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	return h.transition(ctx, payload, func(i *si.StockItem) error { return i.Add(cmd.Amount) }, cmd.ID)
}

// WriteOff
// @Summary Расход со склада
// @Tags inventory
// @Router /api/commands/inventory.write_off_stock [post]
func (h *Handler) WriteOff(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*WriteOffCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	return h.transition(ctx, payload, func(i *si.StockItem) error { return i.WriteOff(cmd.Amount) }, cmd.ID)
}

// Adjust
// @Summary Инвентаризация
// @Tags inventory
// @Router /api/commands/inventory.adjust_stock [post]
func (h *Handler) Adjust(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*AdjustCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	return h.transition(ctx, payload, func(i *si.StockItem) error { return i.Adjust(cmd.NewQuantity) }, cmd.ID)
}

// Archive
// @Summary Архивировать позицию
// @Tags inventory
// @Router /api/commands/inventory.archive_stock_item [post]
func (h *Handler) Archive(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*ArchiveCommand)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	return h.transition(ctx, payload, func(i *si.StockItem) error { return i.Archive() }, cmd.ID)
}
