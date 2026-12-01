package queries

import (
	"context"
	"sync"
)

// DecoderFunc преобразует сырой payload (json, grpc, etc)
// в конкретный query struct
type DecoderFunc func([]byte) (any, error)

type Handler func(ctx context.Context, cmd any) (any, error)

//type HandlerFunc func(ctx context.Context, payload any) (any, error)

type Router interface {
	// Register регистрирует query
	Register(string, Handler, DecoderFunc)
	// Dispatch выполняет query
	Dispatch(ctx context.Context, name string, payload []byte) (any, error)
}

type router struct {
	mu       sync.RWMutex
	handlers map[string]registeredQuery
}

type registeredQuery struct {
	decoder DecoderFunc
	handler Handler
}

func NewRouter() Router {
	return &router{
		handlers: make(map[string]registeredQuery),
	}
}

func (r *router) Register(name string, handler Handler, decoder DecoderFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.handlers[name] = registeredQuery{
		decoder: decoder,
		handler: handler,
	}
}

func (r *router) Dispatch(ctx context.Context, name string, payload []byte) (any, error) {

	r.mu.RLock()
	q, ok := r.handlers[name]
	r.mu.RUnlock()

	if !ok {
		return nil, ErrQueryNotFound
	}

	decoded, err := q.decoder(payload)
	if err != nil {
		return nil, err
	}

	return q.handler(ctx, decoded)
}
