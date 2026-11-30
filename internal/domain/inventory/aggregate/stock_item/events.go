package stockitem

import (
	ev "github.com/samurenkoroma/agro-platform/internal/domain/shared/event"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

const (
	EventCreated    = "inventory.stock_item.created"
	EventAdded      = "inventory.stock_item.added"
	EventWrittenOff = "inventory.stock_item.written_off"
	EventAdjusted   = "inventory.stock_item.adjusted"
	EventArchived   = "inventory.stock_item.archived"
)

type StockItemCreated struct{ ev.BaseEvent }

func NewStockItemCreated(id vo.ID) StockItemCreated {
	return StockItemCreated{ev.NewBaseEvent(id, EventCreated)}
}

type StockAdded struct {
	ev.BaseEvent
	Amount float64
}

func NewStockAdded(id vo.ID, amount float64) StockAdded {
	return StockAdded{BaseEvent: ev.NewBaseEvent(id, EventAdded), Amount: amount}
}

type StockWrittenOff struct {
	ev.BaseEvent
	Amount float64
}

func NewStockWrittenOff(id vo.ID, amount float64) StockWrittenOff {
	return StockWrittenOff{BaseEvent: ev.NewBaseEvent(id, EventWrittenOff), Amount: amount}
}

type StockAdjusted struct {
	ev.BaseEvent
	NewQuantity float64
}

func NewStockAdjusted(id vo.ID, qty float64) StockAdjusted {
	return StockAdjusted{BaseEvent: ev.NewBaseEvent(id, EventAdjusted), NewQuantity: qty}
}

type StockArchived struct{ ev.BaseEvent }

func NewStockArchived(id vo.ID) StockArchived {
	return StockArchived{ev.NewBaseEvent(id, EventArchived)}
}
