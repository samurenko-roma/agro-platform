package event

import "context"

// Handler — обработчик одного события.
type Handler func(ctx context.Context, e DomainEvent) error

// Handlers — map «event_type → список обработчиков».
// Одно событие может иметь несколько handler'ов (порядок — как в слайсе).
type Handlers map[string][]Handler
