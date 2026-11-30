package modules

import (
	lsCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/spatial/layout_snapshot"
	puCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/spatial/production_unit"
	puQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/spatial/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/service"
	pu "github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/postgres/spatial"
	pgspatial "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/spatial/production_unit"
)

func MakeSpatialModule(uow uow.UnitOfWork, db uow.DB) Module {
	areaCalc := service.NewDefaultAreaCalculator(
		pgspatial.NewGeometryAreaProvider(db),
	)
	topology := service.DefaultTopology{}
	puHandler := puCmd.NewProductionUnitHandler(uow, areaCalc, topology)
	snapHandler := lsCmd.NewHandler(uow)

	puProj := puQuery.NewHandler(pu.New(db))
	return Module{
		Commands: []*CommandCNF{
			cmd[puCmd.CreateCommand]("spatial.pu.create", puHandler.Create),
			cmd[puCmd.UpdateCommand]("spatial.pu.update", puHandler.Update),
			cmd[puCmd.ConfigureCommand]("spatial.pu.configure", puHandler.Configure),
			cmd[puCmd.ArchiveCommand]("spatial.pu.archive", puHandler.Archive),
			cmd[lsCmd.CreateSnapshotCommand]("spatial.pu.create_layout_snapshot", snapHandler.Create),
		},
		Queries: []*QueryCNF{
			q[puQuery.OneQuery]("spatial.pu.one", puProj.GetOne),
			q[puQuery.ListRootsQuery]("spatial.pu.list", puProj.GetList),
		},
	}
}
