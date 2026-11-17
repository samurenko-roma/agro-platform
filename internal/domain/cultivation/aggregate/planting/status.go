package planting

// PlantingStatus — статус экземпляра выращивания.
type PlantingStatus string

const (
	PlantingPlanned    PlantingStatus = "planned"    // запланирован (дата посева может быть в будущем)
	PlantingGrowing    PlantingStatus = "growing"    // растёт
	PlantingFruiting   PlantingStatus = "fruiting"   // плодоношение (плоды есть, сбор не начат)
	PlantingHarvesting PlantingStatus = "harvesting" // сбор идёт
	PlantingCompleted  PlantingStatus = "completed"  // завершён
	PlantingFailed     PlantingStatus = "failed"     // неудача (погиб/не взошёл)
	PlantingArchived   PlantingStatus = "archived"   // архив
)

func (s PlantingStatus) IsValid() bool {
	switch s {
	case PlantingPlanned, PlantingGrowing, PlantingFruiting,
		PlantingHarvesting, PlantingCompleted, PlantingFailed, PlantingArchived:
		return true
	}
	return false
}

// IsActive — статус, при котором растение/животное ещё «в работе»
// (unit должен быть занят).
func (s PlantingStatus) IsActive() bool {
	switch s {
	case PlantingGrowing, PlantingFruiting, PlantingHarvesting:
		return true
	}
	return false
}

// IsTerminal — статус, при котором Planting уже не изменится
// (кроме archive).
func (s PlantingStatus) IsTerminal() bool {
	switch s {
	case PlantingCompleted, PlantingFailed:
		return true
	}
	return false
}
