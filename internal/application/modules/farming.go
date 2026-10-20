package modules

import "github.com/samurenkoroma/agro-platform/internal/application/uow"

func MakeFarmingModule(uow uow.UnitOfWork, db uow.DB) Module {
	return Module{
		Commands: []*CommandCNF{},
		Queries:  []*QueryCNF{},
	}
}
