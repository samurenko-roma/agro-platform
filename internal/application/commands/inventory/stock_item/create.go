package stockitem

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	inventory "github.com/samurenkoroma/agro-platform/internal/domain/inventory/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/interfaces/http/response"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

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
