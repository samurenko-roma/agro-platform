package operationevent

import (
	"time"

	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/aggregate"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type OperationEvent struct {
	ev.BaseAggregate
	ID               vo.ID
	Type             OperationType
	FarmID           vo.ID
	TaskID           *vo.ID
	ProductionUnitID *vo.ID
	BatchID          *vo.ID // ← было GrowingCycleID (нейтрально: batch — растение/животное/гриб)
	HarvestBatchID   *vo.ID
	YieldBatchID     *vo.ID
	PerformedBy      *vo.ID
	Timestamp        time.Time
	Payload          Payload
	Metadata         vo.Metadata
}

func New(farmID vo.ID, opType OperationType, taskID *vo.ID) *OperationEvent {
	root := &OperationEvent{
		ID:        vo.NewID(),
		FarmID:    farmID,
		Type:      opType,
		TaskID:    taskID,
		Timestamp: time.Now(),
		Payload:   make(Payload),
		Metadata:  vo.NewMetadata(),
	}
	root.AddEvent(NewOperationRecorded(root.ID, root.TaskID, nil, nil, string(opType), root.Payload, nil, time.Now()))
	return root
}
