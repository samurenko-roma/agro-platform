package stockitem

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventCreated    = "inventory.stock.created"
	EventAdded      = "inventory.stock.added"
	EventWrittenOff = "inventory.stock.written_off"
	EventAdjusted   = "inventory.stock.adjusted"
	EventArchived   = "inventory.stock.archived"
	EventReceived   = "inventory.stock.received"
)

func init() {
	ev.Register(EventCreated, func() ev.DomainEvent { return &StockItemCreated{} })
	ev.Register(EventAdded, func() ev.DomainEvent { return &StockAdded{} })
	ev.Register(EventWrittenOff, func() ev.DomainEvent { return &WrittenOff{} })
	ev.Register(EventAdjusted, func() ev.DomainEvent { return &StockAdjusted{} })
	ev.Register(EventArchived, func() ev.DomainEvent { return &StockArchived{} })
	ev.Register(EventReceived, func() ev.DomainEvent { return &Received{} })
}

type StockItemCreated struct{ ev.BaseEvent }

func NewStockItemCreated(id vo.ID) *StockItemCreated {
	return &StockItemCreated{ev.NewBaseEvent(id, EventCreated)}
}

type StockAdded struct {
	ev.BaseEvent
	Amount float64
}

func NewStockAdded(id vo.ID, amount float64) *StockAdded {
	return &StockAdded{BaseEvent: ev.NewBaseEvent(id, EventAdded), Amount: amount}
}

type WrittenOff struct {
	ev.BaseEvent
	Quantity float64
	Unit     string
	Reason   string
	BatchID  *vo.ID
	TaskID   *vo.ID
}

func NewWrittenOff(id vo.ID, qty float64, unit, reason string, batchID, taskID *vo.ID) *WrittenOff {
	return &WrittenOff{
		BaseEvent: ev.NewBaseEvent(id, EventWrittenOff),
		Quantity:  qty, Unit: unit, Reason: reason, BatchID: batchID, TaskID: taskID,
	}
}

type Received struct {
	ev.BaseEvent
	Quantity float64
	Unit     string
	Source   string // HARVEST | PURCHASE
	BatchID  *vo.ID
}

func NewReceived(id vo.ID, qty float64, unit, source string, batchID *vo.ID) *Received {
	return &Received{
		BaseEvent: ev.NewBaseEvent(id, EventReceived),
		Quantity:  qty, Unit: unit, Source: source, BatchID: batchID,
	}
}

type StockAdjusted struct {
	ev.BaseEvent
	NewQuantity float64
}

func NewStockAdjusted(id vo.ID, qty float64) *StockAdjusted {
	return &StockAdjusted{BaseEvent: ev.NewBaseEvent(id, EventAdjusted), NewQuantity: qty}
}

type StockArchived struct{ ev.BaseEvent }

func NewStockArchived(id vo.ID) *StockArchived {
	return &StockArchived{ev.NewBaseEvent(id, EventArchived)}
}
