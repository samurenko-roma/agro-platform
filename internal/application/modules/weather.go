package modules

import (
	weatherQ "github.com/samurenkoroma/agro-platform/internal/application/queries/weather"
	weathersvc "github.com/samurenkoroma/agro-platform/internal/application/services/weather"
	"github.com/samurenkoroma/agro-platform/pkg/utils"
)

func MakeWeatherModule(svc *weathersvc.Service) Module {
	return Module{
		Queries: []*QueryCNF{
			{RouteName: "weather.get_current", Handler: weatherQ.NewGetCurrent(svc), Decoder: utils.DecodeJSON[weatherQ.GetCurrentQuery]},
			{RouteName: "weather.get_current_for_org", Handler: weatherQ.NewGetCurrentForOrg(svc), Decoder: utils.DecodeJSON[weatherQ.GetCurrentForOrgQuery]},
			{RouteName: "weather.get_forecast", Handler: weatherQ.NewGetForecast(svc), Decoder: utils.DecodeJSON[weatherQ.GetForecastQuery]},
			{RouteName: "weather.get_historical", Handler: weatherQ.NewGetHistorical(svc), Decoder: utils.DecodeJSON[weatherQ.GetHistoricalQuery]},
		},
	}
}
