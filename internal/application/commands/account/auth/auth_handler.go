package auth

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
)

// Handler обрабатывает auth запросы (без CQRS)
type Handler struct {
	uow        uow.UnitOfWork
	jwtService *jwt.Service
}

// NewHandler создает новый Handler
func NewHandler(uow uow.UnitOfWork, jwtService *jwt.Service) *Handler {
	return &Handler{
		uow:        uow,
		jwtService: jwtService,
	}
}
