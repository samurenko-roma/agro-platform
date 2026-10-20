package modules

import (
	itemCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/cultivated_item"
	variantCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/cultivated_variant"
	itemQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/cultivated_item"
	variantQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/cultivated_variant"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/postgres/catalog"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

func MakeCatalogModule(uow uow.UnitOfWork, db uow.DB) Module {
	itemHandler := itemCmd.NewHandler(uow)
	variantHandler := variantCmd.NewHandler(uow)

	return Module{
		Commands: []*CommandCNF{
			{
				RouteName: "catalog.create_item",
				Handler:   itemHandler.Create,
				Decoder:   utils.DecodeJSON[itemCmd.CreateItemCommand],
			},
			{
				RouteName: "catalog.update_item_profile",
				Handler:   itemHandler.UpdateProfile,
				Decoder:   utils.DecodeJSON[itemCmd.UpdateProfileCommand],
			},
			{
				RouteName: "catalog.archive_item",
				Handler:   itemHandler.Archive,
				Decoder:   utils.DecodeJSON[itemCmd.ArchiveCommand],
			},
			{
				RouteName: "catalog.create_variant",
				Handler:   variantHandler.Create,
				Decoder:   utils.DecodeJSON[variantCmd.CreateVariantCommand],
			},
			{
				RouteName: "catalog.archive_variant",
				Handler:   variantHandler.Archive,
				Decoder:   utils.DecodeJSON[variantCmd.ArchiveCommand],
			},
		},
		Queries: []*QueryCNF{
			{
				RouteName: "catalog.get_item",
				Handler:   itemQuery.NewGetOneHandler(catalog.NewItemProjection(db)),
				Decoder:   utils.DecodeJSON[itemQuery.OneQuery],
			},
			{
				RouteName: "catalog.list_items",
				Handler:   itemQuery.NewGetListHandler(catalog.NewItemProjection(db)),
				Decoder:   utils.DecodeJSON[itemQuery.ListQuery],
			},
			{
				RouteName: "catalog.get_variant",
				Handler:   variantQuery.NewGetOneHandler(catalog.NewVariantProjection(db)),
				Decoder:   utils.DecodeJSON[variantQuery.OneQuery],
			},
			{
				RouteName: "catalog.list_variants",
				Handler:   variantQuery.NewGetListHandler(catalog.NewVariantProjection(db)),
				Decoder:   utils.DecodeJSON[variantQuery.ListQuery],
			},
		},
	}
}
