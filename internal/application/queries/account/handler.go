package account

import (
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
)

type Handler struct {
	uow        uow.UnitOfWork
	jwtService *jwt.Service
}

func NewHandler(uow uow.UnitOfWork, jwtService *jwt.Service) Handler {
	return Handler{uow: uow, jwtService: jwtService}
}
