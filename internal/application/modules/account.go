package modules

import (
	"github.com/samurenkoroma/agro-platform/internal/application/commands/account/organization"
	"github.com/samurenkoroma/agro-platform/internal/application/queries/account"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
)

func MakeAccountModule(uow uow.UnitOfWork, jwt *jwt.Service) Module {
	orgHandler := organization.NewOrganizationHandler(uow, jwt)
	userHandler := account.NewHandler(uow, jwt)
	return Module{
		Commands: []*CommandCNF{
			cmd[organization.CreateCommand]("account.organization.create", orgHandler.Create),
			cmd[organization.SwitchCommand]("account.organization.switch", orgHandler.Switch),
		},
		Queries: []*QueryCNF{
			q[account.MeQuery]("account.me", userHandler.Me),
		},
	}
}
