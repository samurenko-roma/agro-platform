package modules

import (
	siCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/inventory/stock_item"
	siQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/inventory/stock_item"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/postgres/inventory"
)

func MakeInventoryModule(uow uow.UnitOfWork, db uow.DB) Module {
	h := siCmd.NewHandler(uow)

	stockProj := siQuery.NewHandler(inventory.NewStockItemProjection(db))
	return Module{
		Commands: []*CommandCNF{
			cmd[siCmd.CreateCommand]("inventory.stock.create", h.Create),
			cmd[siCmd.AddCommand]("inventory.stock.add", h.Add),
			cmd[siCmd.WriteOffCommand]("inventory.stock.write_off", h.WriteOff),
			cmd[siCmd.AdjustCommand]("inventory.stock.adjust", h.Adjust),
			cmd[siCmd.ArchiveCommand]("inventory.stock.archive", h.Archive),
		},
		Queries: []*QueryCNF{
			q[siQuery.OneQuery]("inventory.stock.one", stockProj.GetOne),
			q[siQuery.ListQuery]("inventory.stock.list", stockProj.GetList),
		},
	}
}
