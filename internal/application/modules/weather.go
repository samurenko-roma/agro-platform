package modules

import (
	weatherQ "github.com/samurenkoroma/agro-platform/internal/application/queries/weather"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
)

func MakeWeatherModule(uow uow.UnitOfWork) Module {
	wProj := weatherQ.NewHandler(weathersvc.NewService(uow), uow)
	return Module{

		Queries: []*QueryCNF{
			q[weatherQ.GetCurrentQuery]("weather.current", wProj.GetCurrent),
			q[weatherQ.GetCurrentForOrgQuery]("weather.current_for_org", wProj.CurrentForOrg),
			q[weatherQ.GetHistoricalQuery]("weather.historical", wProj.GetHistorical),
			q[weatherQ.GetForecastQuery]("weather.forecast", wProj.GetForecast),
		},
	}
}
