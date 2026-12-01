package modules

import (
	puCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/spatial/production_unit"
	puQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/spatial/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/service"
	pu "github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/spatial"
	pgspatial "github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/postgres/spatial/production_unit"
)

func MakeSpatialModule(uow uow.UnitOfWork, db uow.DB) Module {
	areaCalc := service.NewDefaultAreaCalculator(
		pgspatial.NewGeometryAreaProvider(db),
	)
	topology := service.DefaultTopology{}

	puHandler := puCmd.NewProductionUnitHandler(uow, areaCalc, topology)

	puProj := puQuery.NewHandler(pu.New(db))
	return Module{
		Commands: []*CommandCNF{
			cmd[puCmd.CreateCommand]("spatial.pu.create", puHandler.Create),
			cmd[puCmd.UpdateCommand]("spatial.pu.update", puHandler.Update),
			cmd[puCmd.ArchiveCommand]("spatial.pu.archive", puHandler.Archive),
		},
		Queries: []*QueryCNF{
			q[puQuery.OneQuery]("spatial.pu.one", puProj.GetOne),
			q[puQuery.ListRootsQuery]("spatial.pu.list", puProj.GetList),
		},
	}
}
