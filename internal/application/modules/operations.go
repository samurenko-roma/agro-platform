package modules

import (
	taskCmd "github.com/samurenkoroma/agro-platform/internal/application/commands/operations/task"
	taskQuery "github.com/samurenkoroma/agro-platform/internal/application/queries/operations/task"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	opsProj "github.com/samurenkoroma/agro-platform/internal/infrastructure/projection/operations"
)

func MakeOperationsModule(uow uow.UnitOfWork, db uow.DB) Module {
	taskHandler := taskCmd.NewHandler(uow)
	taskProj := taskQuery.NewHandler(opsProj.NewTaskProjection(db))

	return Module{
		Commands: []*CommandCNF{
			cmd[taskCmd.CreateCommand]("operations.task.create", taskHandler.Create),
			cmd[taskCmd.AssignCommand]("operations.task.assign", taskHandler.Assign),
			cmd[taskCmd.StartCommand]("operations.task.start", taskHandler.Start),
			cmd[taskCmd.CompleteCommand]("operations.task.complete", taskHandler.Complete),
			cmd[taskCmd.CancelCommand]("operations.task.cancel", taskHandler.Cancel),
		},
		Queries: []*QueryCNF{
			q[taskQuery.ListQuery]("operations.task.list", taskProj.GetList),
		},
	}
}
