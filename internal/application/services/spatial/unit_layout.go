package spatial

import (
	"context"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/repository"
)

type LayoutGenerator interface {
	// Generate создаёт дочерние узлы по схеме и возвращает их.
	// Площадь не вычисляется — это ответственность вызывающего
	// (Configure), чтобы генератор не зависел от AreaCalculator.
	Generate(ctx context.Context, parent *pu.ProductionUnit, schema pu.LayoutSchema) ([]*pu.ProductionUnit, error)
}

type generator struct {
	repo     repository.ProductionUnitRepository
	exec     uow.Execution
	topology pu.TopologyRules
}

func (g generator) Generate(ctx context.Context, parent *pu.ProductionUnit, schema pu.LayoutSchema) ([]*pu.ProductionUnit, error) {
	nextSeq := make(map[pu.ProductionUnitType]int)
	created := make([]*pu.ProductionUnit, 0, len(schema.Elements))

	for _, element := range schema.Elements {
		unitType := element.Type.ToUpper()

		if !g.topology.CanAttach(parent.Type, unitType) {
			return nil, fmt.Errorf("layout: %s cannot contain %s", parent.Type, unitType)
		}

		seq, ok := nextSeq[unitType]
		if !ok {
			s, err := g.repo.GetNextSequence(ctx, parent.OwnerID, &parent.ID, unitType)
			if err != nil {
				return nil, err
			}
			seq = s
		}

		code := pu.BuildCode(parent.Code, unitType, seq)

		name := element.Name
		unit := pu.New(parent.OwnerID, &parent.ID, unitType, code, &name, seq)
		unit.AddDimensions(&pu.Dimensions{Length: &element.Length, Width: &element.Width})
		unit.Properties.Position = &valueobject.Position{
			X: element.X,
			Y: element.Y,
		}

		if err := g.repo.Save(ctx, unit); err != nil {
			return nil, err
		}
		g.exec.RegisterAggregate(unit)

		created = append(created, unit)
		nextSeq[unitType] = seq + 1
	}

	return created, nil
}

func NewUnitLayoutGenerator(repo repository.ProductionUnitRepository, exec uow.Execution, topology pu.TopologyRules) LayoutGenerator {
	return generator{
		repo:     repo,
		exec:     exec,
		topology: topology,
	}
}
