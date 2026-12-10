package productionunit

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type ProductionUnitStatus string

const (
	Growing     ProductionUnitStatus = "growing"
	Preparation ProductionUnitStatus = "preparation"
	Empty       ProductionUnitStatus = "empty"
)

type Element struct {
	Id     string             `json:"id"`
	Type   ProductionUnitType `json:"type"`
	X      float64            `json:"x"`
	Y      float64            `json:"y"`
	Width  float64            `json:"width"`
	Length float64            `json:"length"`
	Name   string             `json:"name"`
}

type LayoutSchema struct {
	Elements []Element `json:"elements"`
}

type ProductionUnit struct {
	ev.BaseAggregate
	OwnerID    vo.ID
	ID         vo.ID
	ParentID   *vo.ID
	Type       ProductionUnitType
	Code       string
	Area       float64
	Geometry   vo.Geometry
	Properties *Properties
	Status     ProductionUnitStatus
	Sequence   int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}

func New(
	ownerID vo.ID,
	parent *ProductionUnit,
	unitType ProductionUnitType,
	name *string,
	sequence int,
) *ProductionUnit {
	now := time.Now()
	parentCode := ""
	var parentID *vo.ID

	if parent != nil {
		parentCode = parent.Code
		parentID = &parent.ID
	}

	code := BuildCode(parentCode, unitType, sequence)
	displayName := ""
	if name != nil {
		displayName = *name
	}
	root := &ProductionUnit{
		ID:         vo.NewID(),
		ParentID:   parentID,
		OwnerID:    ownerID,
		Code:       code,
		Sequence:   sequence,
		Type:       unitType,
		Status:     Empty,
		Properties: NewProps(displayName, ""),
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	root.AddEvent(NewProductionUnitCreated(root.ID))

	return root
}

// Attach привязывает узел к родителю. Инварианты:
//   - родитель существует и не архивный;
//   - сам узел не архивный и ещё не имеет родителя;
//   - типы parent→child допустимы по правилам топологии;
//   - owner совпадает.
//
// Code и Sequence не меняются — задаются один раз при New.
// Проверка циклов (parent не является потомком obj) — ответственность
// сервиса/БД: агрегат не имеет доступа к дереву.
func (obj *ProductionUnit) Attach(parent *ProductionUnit, rules TopologyRules) error {
	if parent == nil {
		return ErrParentNotFound
	}
	if obj.ParentID != nil {
		return ErrAlreadyHasParent
	}
	if obj.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	if parent.ArchivedAt != nil {
		return ErrParentArchived
	}
	if rules == nil {
		return ErrTopologyRulesRequired
	}
	if obj.OwnerID != parent.OwnerID {
		return ErrCrossOwner
	}
	if !rules.CanAttach(parent.Type, obj.Type) {
		return ErrInvalidHierarchy
	}

	obj.ParentID = &parent.ID
	obj.UpdatedAt = time.Now()
	obj.AddEvent(NewProductionUnitAttached(obj.ID, parent.ID))
	return nil
}

func (obj *ProductionUnit) SetArea(squareMeters float64) {
	obj.Area = squareMeters
	obj.UpdatedAt = time.Now()
}

// AddDimensions задаёт размеры узла. Width/Length — в метрах.
// Площадь здесь НЕ вычисляется: это политика AreaCalculator (сервис),
// зависящая от типа узла и наличия geometry.
func (obj *ProductionUnit) AddDimensions(dim *Dimensions) {
	obj.Properties.Dimensions = dim
	obj.UpdatedAt = time.Now()
}

// SetGeometry задаёт геопривязку контура узла в виде стандартного GeoJSON.
// Площадь здесь НЕ вычисляется: это политика AreaCalculator (сервис).
// Для Polygon/MultiPolygon сервис вызовет GeometryAreaProvider (PostGIS
// ST_Area), для прямоугольников без geometry — w*l по Dimensions.
func (obj *ProductionUnit) SetGeometry(geometry vo.Geometry) error {
	if err := geometry.Validate(); err != nil {
		return err
	}
	obj.Geometry = geometry
	obj.UpdatedAt = time.Now()
	return nil
}

func (obj *ProductionUnit) UpdateSchema(schema json.RawMessage) {
	if obj.Properties == nil {
		obj.Properties = NewProps("", "")
	}
	obj.Properties.Metadata["schema"] = schema
	obj.UpdatedAt = time.Now()
}

// Archive помечает узел архивным. Архивные узлы:
//   - не отдаются в ListRoots/Tree (см. проекцию),
//   - не могут стать родителем нового узла (см. Attach),
//   - не могут быть архивированы повторно.
func (obj *ProductionUnit) Archive() error {
	if obj.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	obj.ArchivedAt = &now
	obj.UpdatedAt = now
	obj.AddEvent(NewProductionUnitArchived(obj.ID))
	return nil
}

func BuildCode(parentCode string, unitType ProductionUnitType, seq int) string {
	part := fmt.Sprintf("%s%02d", strings.ToUpper(string(unitType)), seq)

	if parentCode == "" {
		return part
	}

	return parentCode + "-" + part
}

// Occupy переводит узел в статус Growing.
// Идемпотентен: если уже Growing — no-op без события.
// Архивный узел изменить нельзя.
func (obj *ProductionUnit) Occupy() error {
	if obj.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	if obj.Status == Growing {
		return nil
	}
	obj.Status = Growing
	obj.UpdatedAt = time.Now()
	obj.AddEvent(NewProductionUnitOccupied(obj.ID))
	return nil
}

// Release переводит узел в статус Empty.
// Идемпотентен: если уже Empty — no-op без события.
// Архивный узел изменить нельзя.
func (obj *ProductionUnit) Release() error {
	if obj.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	if obj.Status == Empty {
		return nil
	}
	obj.Status = Empty
	obj.UpdatedAt = time.Now()
	obj.AddEvent(NewProductionUnitReleased(obj.ID))
	return nil
}

// SetPreparation переводит узел в статус Preparation.
// Идемпотентен: если уже Preparation — no-op без события.
// Архивный узел изменить нельзя.
func (obj *ProductionUnit) SetPreparation() error {
	if obj.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	if obj.Status == Preparation {
		return nil
	}
	obj.Status = Preparation
	obj.UpdatedAt = time.Now()
	obj.AddEvent(NewProductionUnitInPreparation(obj.ID))
	return nil
}
