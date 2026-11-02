package productionunit

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/service"
)

type Handler struct {
	uow      uow.UnitOfWork
	areaCalc service.AreaCalculator
	topology pu.TopologyRules
}

func NewProductionUnitHandler(uow uow.UnitOfWork, areaCalc service.AreaCalculator, topology pu.TopologyRules) *Handler {
	return &Handler{uow: uow, areaCalc: areaCalc, topology: topology}
}
