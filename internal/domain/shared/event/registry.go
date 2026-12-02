package event

import "sync"

var (
	registryMu sync.RWMutex
	registry   = map[string]func() DomainEvent{}
)

func Register(eventType string, factory func() DomainEvent) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[eventType] = factory
}

func NewFromType(eventType string) (DomainEvent, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	f, ok := registry[eventType]
	if !ok {
		return nil, false
	}
	return f(), true
}
