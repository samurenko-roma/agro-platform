package stockitem

import "time"

// Add — приход на склад.
func (s *StockItem) Add(amount float64) error {
	if amount <= 0 {
		return ErrInvalidQuantity
	}
	s.Quantity += amount
	s.UpdatedAt = time.Now()
	s.AddEvent(NewStockAdded(s.ID, amount))
	return nil
}

// WriteOff — расход со склада.
func (s *StockItem) WriteOff(amount float64) error {
	if amount <= 0 {
		return ErrInvalidQuantity
	}
	if s.Quantity < amount {
		return ErrInsufficientQuantity
	}
	s.Quantity -= amount
	s.UpdatedAt = time.Now()
	s.AddEvent(NewWrittenOff(s.ID, amount, string(s.Unit), "+", nil, nil))
	return nil
}

// Adjust — инвентаризация (установить новое количество).
func (s *StockItem) Adjust(newQuantity float64) error {
	if newQuantity < 0 {
		return ErrInvalidQuantity
	}
	s.Quantity = newQuantity
	s.UpdatedAt = time.Now()
	s.AddEvent(NewStockAdjusted(s.ID, newQuantity))
	return nil
}

// Archive — пометить архивным. Идемпотентно.
func (s *StockItem) Archive() error {
	if s.ArchivedAt != nil {
		return ErrAlreadyArchived
	}
	now := time.Now()
	s.ArchivedAt = &now
	s.UpdatedAt = now
	s.AddEvent(NewStockArchived(s.ID))
	return nil
}
