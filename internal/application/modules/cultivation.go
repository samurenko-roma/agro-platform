package modules

import (
	bCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/cultivation/batch"
	gpCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/cultivation/growing_plan"
	bQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/cultivation/batch"
	gpQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/cultivation/growing_plan"
	"github.com/samurenkoroma/agro-platform/internal/application/services/gdd"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/postgres/cultivation"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

func MakeCultivationModule(uow uow.UnitOfWork, db uow.DB, svc *weathersvc.Service) Module {
	gpH := gpCmd.NewHandler(uow)
	plH := bCmd.NewHandler(uow)
	gpProj := cultivation.NewGrowingPlanProjection(db)
	plProj := cultivation.NewBatchProjection(db)

	gddSvc := gdd.NewService(uow, svc)
	return Module{
		Commands: []*CommandCNF{
			{RouteName: "cultivation.growing_plan.create", Handler: gpH.Create, Decoder: utils.DecodeJSON[gpCmd.CreateCommand]},
			{RouteName: "cultivation.growing_plan.update", Handler: gpH.Update, Decoder: utils.DecodeJSON[gpCmd.UpdateCommand]},
			{RouteName: "cultivation.growing_plan.add_stage", Handler: gpH.AddStage, Decoder: utils.DecodeJSON[gpCmd.AddStageCommand]},
			{RouteName: "cultivation.growing_plan.update_stage", Handler: gpH.UpdateStage, Decoder: utils.DecodeJSON[gpCmd.UpdateStageCommand]},
			{RouteName: "cultivation.growing_plan.remove_stage", Handler: gpH.RemoveStage, Decoder: utils.DecodeJSON[gpCmd.RemoveStageCommand]},
			{RouteName: "cultivation.growing_plan.archive", Handler: gpH.Archive, Decoder: utils.DecodeJSON[gpCmd.ArchiveCommand]},
			{RouteName: "cultivation.batch.create", Handler: plH.Create, Decoder: utils.DecodeJSON[bCmd.CreateCommand]},
			{RouteName: "cultivation.batch.start", Handler: plH.Start, Decoder: utils.DecodeJSON[bCmd.IDCommand]},
			{RouteName: "cultivation.batch.set_fruiting", Handler: plH.SetFruiting, Decoder: utils.DecodeJSON[bCmd.IDCommand]},
			{RouteName: "cultivation.batch.start_harvesting", Handler: plH.StartHarvesting, Decoder: utils.DecodeJSON[bCmd.IDCommand]},
			{RouteName: "cultivation.batch.complete", Handler: plH.Complete, Decoder: utils.DecodeJSON[bCmd.IDCommand]},
			{RouteName: "cultivation.batch.fail", Handler: plH.Fail, Decoder: utils.DecodeJSON[bCmd.IDCommand]},
			{RouteName: "cultivation.batch.archive", Handler: plH.Archive, Decoder: utils.DecodeJSON[bCmd.IDCommand]},
		},
		Queries: []*QueryCNF{
			{RouteName: "cultivation.growing_plan.get_one", Handler: gpQuery.NewGetOne(gpProj), Decoder: utils.DecodeJSON[gpQuery.GetOneQuery]},
			{RouteName: "cultivation.growing_plans.get_list", Handler: gpQuery.NewList(gpProj), Decoder: utils.DecodeJSON[gpQuery.ListQuery]},
			{RouteName: "cultivation.batch.get_one", Handler: bQuery.NewGetOne(plProj), Decoder: utils.DecodeJSON[bQuery.GetOneQuery]},
			{RouteName: "cultivation.batch.get_list", Handler: bQuery.NewList(plProj), Decoder: utils.DecodeJSON[bQuery.ListQuery]},
			{RouteName: "cultivation.batch.get_gdd", Handler: bQuery.NewGetGDD(gddSvc), Decoder: utils.DecodeJSON[bQuery.GetGDDQuery]},
		},
	}
}
