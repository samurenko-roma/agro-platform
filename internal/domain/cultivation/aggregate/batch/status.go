package batch

// BatchStatus — статус экземпляра выращивания.
type BatchStatus string

const (
	BatchPlanned    BatchStatus = "planned"    // запланирован (дата посева может быть в будущем)
	BatchGrowing    BatchStatus = "growing"    // растёт
	BatchFruiting   BatchStatus = "fruiting"   // плодоношение (плоды есть, сбор не начат)
	BatchHarvesting BatchStatus = "harvesting" // сбор идёт
	BatchCompleted  BatchStatus = "completed"  // завершён
	BatchFailed     BatchStatus = "failed"     // неудача (погиб/не взошёл)
	BatchArchived   BatchStatus = "archived"   // архив
)

func (s BatchStatus) IsValid() bool {
	switch s {
	case BatchPlanned, BatchGrowing, BatchFruiting,
		BatchHarvesting, BatchCompleted, BatchFailed, BatchArchived:
		return true
	}
	return false
}

// IsActive — статус, при котором растение/животное ещё «в работе»
// (unit должен быть занят).
func (s BatchStatus) IsActive() bool {
	switch s {
	case BatchGrowing, BatchFruiting, BatchHarvesting:
		return true
	}
	return false
}

// IsTerminal — статус, при котором Batch уже не изменится
// (кроме archive).
func (s BatchStatus) IsTerminal() bool {
	switch s {
	case BatchCompleted, BatchFailed:
		return true
	}
	return false
}
