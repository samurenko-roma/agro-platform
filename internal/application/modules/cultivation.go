package modules

import (
	gpCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/cultivation/growing_plan"
	gpQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/cultivation/growing_plan"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/postgres/cultivation"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

func MakeCultivationModule(uow uow.UnitOfWork, db uow.DB) Module {
	h := gpCmd.NewHandler(uow)
	proj := cultivation.NewGrowingPlanProjection(db)

	return Module{
		Commands: []*CommandCNF{
			{
				RouteName: "cultivation.create_growing_plan",
				Handler:   h.Create,
				Decoder:   utils.DecodeJSON[gpCmd.CreateCommand],
			},
			{
				RouteName: "cultivation.update_growing_plan",
				Handler:   h.Update,
				Decoder:   utils.DecodeJSON[gpCmd.UpdateCommand],
			},
			{
				RouteName: "cultivation.add_growing_plan_stage",
				Handler:   h.AddStage,
				Decoder:   utils.DecodeJSON[gpCmd.AddStageCommand],
			},
			{
				RouteName: "cultivation.update_growing_plan_stage",
				Handler:   h.UpdateStage,
				Decoder:   utils.DecodeJSON[gpCmd.UpdateStageCommand],
			},
			{
				RouteName: "cultivation.remove_growing_plan_stage",
				Handler:   h.RemoveStage,
				Decoder:   utils.DecodeJSON[gpCmd.RemoveStageCommand],
			},
			{
				RouteName: "cultivation.archive_growing_plan",
				Handler:   h.Archive,
				Decoder:   utils.DecodeJSON[gpCmd.ArchiveCommand],
			},
		},
		Queries: []*QueryCNF{
			{
				RouteName: "cultivation.get_growing_plan",
				Handler:   gpQuery.NewGetOne(proj),
				Decoder:   utils.DecodeJSON[gpQuery.GetOneQuery],
			},
			{
				RouteName: "cultivation.list_growing_plans",
				Handler:   gpQuery.NewList(proj),
				Decoder:   utils.DecodeJSON[gpQuery.ListQuery],
			},
		},
	}
}
