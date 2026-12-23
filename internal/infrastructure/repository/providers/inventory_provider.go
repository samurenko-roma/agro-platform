package providers

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/inventory/repository"
	inmemory "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/inmemory/inventory"
	postgres "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/inventory"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type inventoryProvider struct {
	db         uow.DB
	inMemory   bool
	stockItems domain.StockItemRepository
}

func NewInventoryProvider(db uow.DB, inMemory bool) repository.RepositoryProvider {
	return &inventoryProvider{db: db, inMemory: inMemory}
}

func (p *inventoryProvider) ProviderName() string { return "inventory" }

func (p *inventoryProvider) StockItems() domain.StockItemRepository {
	if p.stockItems == nil {
		if p.inMemory {
			p.stockItems = inmemory.NewStockItemRepository()
		} else {
			p.stockItems = postgres.NewStockItemRepository(p.db)
		}
	}
	return p.stockItems
}

var _ domain.InventoryProvider = (*inventoryProvider)(nil)
