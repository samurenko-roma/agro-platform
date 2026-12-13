package productionunit

import (
	"encoding/json"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
)

type CreateCommand struct {
	Type         pu.ProductionUnitType `json:"type" validate:"required"`
	ParentID     *vo.ID                `json:"parentId,omitempty"`
	Capabilities []string              `json:"capabilities,omitempty" validate:"omitempty,oneof=soil irrigation fertigation drainage hydroponic aeroponic nutrientControl lighting climateControl sensorSupport automation slotBased mobile"`
	Name         *string               `json:"name,omitempty"`
	Dimensions   *pu.Dimensions        `json:"dimensions,omitempty"`
	Geometry     *vo.Geometry          `json:"geometry,omitempty"`
	Area         *pu.AreaInput         `json:"area,omitempty"`
	Position     *vo.Position          `json:"position,omitempty"`
	Children     []Children            `json:"children,omitempty"`
}

type Children struct {
	Type       pu.ProductionUnitType `json:"type" validate:"required"`
	Name       string                `json:"name" validate:"required"`
	Dimensions *pu.Dimensions        `json:"dimensions,omitempty"`
	Geometry   *vo.Geometry          `json:"geometry,omitempty"`
	Area       *pu.AreaInput         `json:"area,omitempty"`
	Position   *vo.Position          `json:"position,omitempty"`
}

type UpdateCommand struct {
	Id     vo.ID           `json:"id"`
	Schema json.RawMessage `json:"schema,omitempty"`
}

type ConfigureCommand struct {
	Id     vo.ID        `json:"id"`
	Schema LayoutSchema `json:"schema"`
}

type Element struct {
	Id     string                `json:"id"`
	Type   pu.ProductionUnitType `json:"type"`
	X      float64               `json:"x"`
	Y      float64               `json:"y"`
	Width  float64               `json:"width"`
	Length float64               `json:"length"`
	Name   string                `json:"name"`
}

type LayoutSchema struct {
	Elements []Element `json:"elements"`
}

type ArchiveCommand struct {
	Id vo.ID `json:"id" validate:"required"`
}
