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
)

func MakeCatalogModule(uow uow.UnitOfWork, db uow.DB) Module {
	itemHandler := itemCmd.NewHandler(uow)
	variantHandler := variantCmd.NewHandler(uow)
	matHandler := matCmd.NewHandler(uow)
	assetHandler := assetCmd.NewHandler(uow)

	ciProj := itemQuery.NewHandler(pgcatalog.NewItemProjection(db))
	cvProj := variantQuery.NewHandler(pgcatalog.NewVariantProjection(db))
	assetProj := assetQuery.NewHandler(pgcatalog.NewAssetProjection(db))
	matProj := matQuery.NewHandler(pgcatalog.NewMaterialProjection(db))

	return Module{
		Commands: []*CommandCNF{
			cmd[itemCmd.CreateItemCommand]("catalog.cultivated.create_item", itemHandler.Create),
			cmd[itemCmd.UpdateProfileCommand]("catalog.cultivated.update_item_profile", itemHandler.UpdateProfile),
			cmd[itemCmd.ArchiveCommand]("catalog.cultivated.archive_item", itemHandler.Archive),

			cmd[variantCmd.CreateVariantCommand]("catalog.cultivated.create_variant", variantHandler.Create),
			cmd[variantCmd.ArchiveCommand]("catalog.cultivated.archive_variant", variantHandler.Archive),

			cmd[matCmd.CreateCommand]("catalog.material.create", matHandler.Create),
			cmd[matCmd.UpdateCommand]("catalog.material.update", matHandler.Update),
			cmd[matCmd.ArchiveCommand]("catalog.material.archive", matHandler.Archive),

			cmd[assetCmd.CreateCommand]("catalog.asset.create", assetHandler.Create),
			cmd[assetCmd.UpdateCommand]("catalog.asset.update", assetHandler.Update),
			cmd[assetCmd.ArchiveCommand]("catalog.asset.archive", assetHandler.Archive),
		},
		Queries: []*QueryCNF{
			q[itemQuery.OneQuery]("catalog.cultivated.one_item", ciProj.GetOne),
			q[itemQuery.ListQuery]("catalog.cultivated.list_items", ciProj.GetList),

			q[variantQuery.OneQuery]("catalog.cultivated.one_variant", cvProj.GetOne),
			q[variantQuery.ListQuery]("catalog.cultivated.list_variants", cvProj.GetList),

			q[matQuery.OneQuery]("catalog.material.one", matProj.GetOne),
			q[matQuery.ListQuery]("catalog.materials.list", matProj.GetList),

			q[assetQuery.OneQuery]("catalog.asset.one", assetProj.GetOne),
			q[assetQuery.ListQuery]("catalog.assets.list", assetProj.GetList),
		},
	}
}
