package modules

import (
	itemCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/cultivated_item"
	variantCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/cultivated_variant"
	itemQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/cultivated_item"
	variantQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/cultivated_variant"

	assetCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/asset"
	matCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/catalog/material"
	assetQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/asset"
	matQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/catalog/material"
	pgcatalog "github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/postgres/catalog"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

func MakeCatalogModule(uow uow.UnitOfWork, db uow.DB) Module {
	itemHandler := itemCmd.NewHandler(uow)
	variantHandler := variantCmd.NewHandler(uow)
	matHandler := matCmd.NewHandler(uow)
	assetHandler := assetCmd.NewHandler(uow)

	itemProj := pgcatalog.NewItemProjection(db)
	variantProj := pgcatalog.NewVariantProjection(db)
	matProj := pgcatalog.NewMaterialProjection(db)
	assetProj := pgcatalog.NewAssetProjection(db)

	return Module{
		Commands: []*CommandCNF{
			cmd[itemCmd.CreateItemCommand]("catalog.item.create", itemHandler.Create),
			cmd[itemCmd.UpdateProfileCommand]("catalog.update_item_profile", itemHandler.UpdateProfile),
			cmd[itemCmd.ArchiveCommand]("catalog.archive_item", itemHandler.Archive),

			cmd[variantCmd.CreateVariantCommand]("catalog.create_variant", variantHandler.Create),

			cmd[matCmd.CreateCommand]("catalog.material.create", matHandler.Create),
			cmd[matCmd.UpdateCommand]("catalog.material.update", matHandler.Update),
			cmd("catalog.material.archive", matHandler.Archive, utils.DecodeJSON[matCmd.ArchiveCommand]),

			cmd("catalog.asset.create", assetHandler.Create, utils.DecodeJSON[assetCmd.CreateCommand]),
			cmd("catalog.asset.update", assetHandler.Update, utils.DecodeJSON[assetCmd.UpdateCommand]),
			cmd("catalog.asset.archive", assetHandler.Archive, utils.DecodeJSON[assetCmd.ArchiveCommand]),
		},
		Queries: []*QueryCNF{
			{RouteName: "catalog.get_item", Handler: itemQuery.NewGetOneHandler(itemProj), Decoder: utils.DecodeJSON[itemQuery.OneQuery]},
			{RouteName: "catalog.list_items", Handler: itemQuery.NewGetListHandler(itemProj), Decoder: utils.DecodeJSON[itemQuery.ListQuery]},
			{RouteName: "catalog.get_variant", Handler: variantQuery.NewGetOneHandler(variantProj), Decoder: utils.DecodeJSON[variantQuery.OneQuery]},
			{RouteName: "catalog.list_variants", Handler: variantQuery.NewGetListHandler(variantProj), Decoder: utils.DecodeJSON[variantQuery.ListQuery]},
			{RouteName: "catalog.material.get_one", Handler: matQuery.NewGetOne(matProj), Decoder: utils.DecodeJSON[matQuery.GetOneQuery]},
			{RouteName: "catalog.materials.get_list", Handler: matQuery.NewList(matProj), Decoder: utils.DecodeJSON[matQuery.ListQuery]},

			{RouteName: "catalog.asset.get_one", Handler: assetQuery.NewGetOne(assetProj), Decoder: utils.DecodeJSON[assetQuery.GetOneQuery]},
			{RouteName: "catalog.assets.get_list", Handler: assetQuery.NewList(assetProj), Decoder: utils.DecodeJSON[assetQuery.ListQuery]},
		},
	}
}
