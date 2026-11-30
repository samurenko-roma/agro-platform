package repository

import "github.com/samurenkoroma/agro-platform/internal/shared/repository"

type InventoryProvider interface {
	repository.RepositoryProvider
	StockItems() StockItemRepository
}
