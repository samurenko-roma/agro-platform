package modules

import (
	siCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/inventory/stock_item"
	siQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/inventory/stock_item"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/postgres/inventory"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

func MakeInventoryModule(uow uow.UnitOfWork, db uow.DB) Module {
	h := siCmd.NewHandler(uow)
	proj := inventory.NewStockItemProjection(db)
	return Module{
		Commands: []*CommandCNF{
			{RouteName: "inventory.create_stock_item", Handler: h.Create, Decoder: utils.DecodeJSON[siCmd.CreateCommand]},
			{RouteName: "inventory.add_stock", Handler: h.Add, Decoder: utils.DecodeJSON[siCmd.AddCommand]},
			{RouteName: "inventory.write_off_stock", Handler: h.WriteOff, Decoder: utils.DecodeJSON[siCmd.WriteOffCommand]},
			{RouteName: "inventory.adjust_stock", Handler: h.Adjust, Decoder: utils.DecodeJSON[siCmd.AdjustCommand]},
			{RouteName: "inventory.archive_stock_item", Handler: h.Archive, Decoder: utils.DecodeJSON[siCmd.ArchiveCommand]},
		},
		Queries: []*QueryCNF{
			{RouteName: "inventory.get_stock_item", Handler: siQuery.NewGetOne(proj), Decoder: utils.DecodeJSON[siQuery.GetOneQuery]},
			{RouteName: "inventory.list_stock_items", Handler: siQuery.NewList(proj), Decoder: utils.DecodeJSON[siQuery.ListQuery]},
		},
	}
}
