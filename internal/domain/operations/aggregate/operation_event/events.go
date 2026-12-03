package operationevent

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const EventOperationRecorded = "operations.operation.recorded"

func init() {
	ev.Register(EventOperationRecorded, func() ev.DomainEvent { return &OperationRecorded{} })
}

type OperationRecorded struct {
	ev.BaseEvent
	TaskID           *vo.ID
	BatchID          *vo.ID
	ProductionUnitID *vo.ID
	OperationType    string
	Payload          map[string]any
	PerformedBy      *vo.ID
}

func NewOperationRecorded(
	id vo.ID,
	taskID, batchID, unitID *vo.ID,
	operationType string,
	payload map[string]any,
	performedBy *vo.ID,
	at time.Time,
) *OperationRecorded {
	return &OperationRecorded{
		BaseEvent:        ev.NewBaseEvent(id, EventOperationRecorded),
		TaskID:           taskID,
		BatchID:          batchID,
		ProductionUnitID: unitID,
		OperationType:    operationType,
		Payload:          payload,
		PerformedBy:      performedBy,
	}
}
