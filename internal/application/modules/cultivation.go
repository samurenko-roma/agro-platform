package modules

import (
	bCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/cultivation/batch"
	gpCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/cultivation/growing_plan"
	bQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/cultivation/batch"
	gpQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/cultivation/growing_plan"
	"github.com/samurenkoroma/agro-platform/internal/application/services/gdd"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	cultivation2 "github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/cultivation"
)

func MakeCultivationModule(uow uow.UnitOfWork, db uow.DB, svc *weathersvc.Service) Module {
	gpH := gpCmd.NewHandler(uow)
	plH := bCmd.NewHandler(uow)

	batchProj := bQuery.NewHandler(cultivation2.NewBatchProjection(db), gdd.NewService(uow, svc))
	gpProj := gpQuery.NewHandler(cultivation2.NewGrowingPlanProjection(db))
	return Module{
		Commands: []*CommandCNF{
			cmd[gpCmd.CreateCommand]("cultivation.gp.create", gpH.Create),
			cmd[gpCmd.UpdateCommand]("cultivation.gp.update", gpH.Update),
			cmd[gpCmd.ArchiveCommand]("cultivation.gp.archive", gpH.Archive),
			cmd[gpCmd.AddStageCommand]("cultivation.gp.add_stage", gpH.AddStage),
			cmd[gpCmd.UpdateStageCommand]("cultivation.gp.update_stage", gpH.UpdateStage),
			cmd[gpCmd.RemoveStageCommand]("cultivation.gp.remove_stage", gpH.RemoveStage),

			cmd[bCmd.CreateCommand]("cultivation.batch.create", plH.Create),
			cmd[bCmd.IDCommand]("cultivation.batch.start", plH.Start),
			cmd[bCmd.IDCommand]("cultivation.batch.set_fruiting", plH.SetFruiting),
			cmd[bCmd.IDCommand]("cultivation.batch.start_harvesting", plH.StartHarvesting),
			cmd[bCmd.IDCommand]("cultivation.batch.complete", plH.Complete),
			cmd[bCmd.IDCommand]("cultivation.batch.fail", plH.Fail),
			cmd[bCmd.IDCommand]("cultivation.batch.archive", plH.Archive),
			cmd[bCmd.HarvestCommand]("cultivation.batch.harvest", plH.Harvest),
		},
		Queries: []*QueryCNF{
			q[gpQuery.OneQuery]("cultivation.gp.one", gpProj.GetOne),
			q[gpQuery.ListQuery]("cultivation.gp.list", gpProj.GetList),
			q[bQuery.OneQuery]("cultivation.batch.one", batchProj.GetOne),
			q[bQuery.ListQuery]("cultivation.batch.list", batchProj.GetList),
			q[bQuery.GDDQuery]("cultivation.batch.gdd", batchProj.GetGDD),
		},
	}
}
