package commands

import (
	"context"
	"encoding/json"
	"errors"
)

type Handler func(ctx context.Context, cmd any) (any, error)

type DecoderFunc func([]byte) (any, error)

type Router interface {
	Register(string, Handler, DecoderFunc)
	Dispatch(ctx context.Context, commandName string, cmd any) (any, error)
	ResolveCommandPayload(string, json.RawMessage) (any, error)
	Lookup(commandName string) (Handler, bool)
}

type router struct {
	handlers map[string]Handler
	decoders map[string]DecoderFunc
}

func NewRouter() Router {
	return &router{
		handlers: make(map[string]Handler),
		decoders: make(map[string]DecoderFunc),
	}
}

func (r *router) Lookup(commandName string) (Handler, bool) {
	h, ok := r.handlers[commandName]
	return h, ok
}

func (r *router) Register(cmd string, handler Handler, decoder DecoderFunc) {
	r.handlers[cmd] = handler
	r.decoders[cmd] = decoder
}

func (r *router) Dispatch(ctx context.Context, commandName string, cmd any) (any, error) {
	handler, ok := r.handlers[commandName]
	if !ok {
		return nil, ErrCommandNotFound
	}
	return handler(ctx, cmd)
}

func (r *router) ResolveCommandPayload(commandName string, data json.RawMessage) (any, error) {
	decoder, ok := r.decoders[commandName]
	if !ok {
		return nil, errors.New("decoder not found")
	}

	return decoder(data)
}
