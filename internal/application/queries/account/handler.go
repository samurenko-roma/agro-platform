package account

import (
	"context"
	"fmt"

	"github.com/samurenkoroma/agro-platform/internal/application/commands/account/auth"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/user"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/account/repository"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

type Handler struct {
	uow        uow.UnitOfWork
	jwtService *jwt.Service
}

func NewHandler(uow uow.UnitOfWork, jwtService *jwt.Service) Handler {
	return Handler{uow: uow, jwtService: jwtService}
}

type MeQuery struct {
}

// MeResponse ответ с информацией о текущем пользователе
type MeResponse struct {
	User         auth.User               `json:"user"`
	Organization []*UserOrganizationInfo `json:"organizations"`
	CurrentOrgId string                  `json:"currentOrgId"`
}

type UserOrganizationInfo struct {
	OrganizationID   string       `json:"id"`
	OrganizationName string       `json:"name"`
	Role             string       `json:"role"`
	RoleName         string       `json:"roleName"`
	Location         *vo.Geometry `json:"location,omitempty"` // Point(4326)
}

// Me
// @Summary Текущий пользователь
// @Description Текущий пользователь + список организаций, в которых он состоит
// @Tags account
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=MeResponse}
// @Router /api/queries/account.me [post]
func (h *Handler) Me(ctx context.Context, cmd any) (any, error) {
	userID, ok := ctxkeys.FromContext(ctx, ctxkeys.UserID)
	if !ok {
		return nil, user.ErrUnauthorized
	}

	return h.uow.Execute(ctx, providers.NewAccountProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		authProvider, ok := provider.(domain.AccountProvider)
		if !ok {
			return nil, fmt.Errorf("expected FarmProvider, got %T", provider)
		}

		userRepo := authProvider.Users()
		membershipRepo := authProvider.Memberships()
		orgRepo := authProvider.Organizations()

		// Получаем пользователя
		u, err := userRepo.FindByID(ctx, userID)
		if err != nil {
			return nil, err
		}

		orgs, err := orgRepo.ListByUser(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		var organizations []*UserOrganizationInfo
		for _, o := range orgs {
			member, err2 := membershipRepo.FindByUserAndOrganization(ctx, u.ID, o.ID)
			if err2 != nil {
				return nil, err2
			}
			organizations = append(organizations, &UserOrganizationInfo{
				OrganizationID:   o.ID,
				OrganizationName: o.Name,
				Role:             member.GetRoleName(),
				Location:         o.Location,
			})
		}
		return MeResponse{
			User: auth.User{
				Id:    u.ID,
				Name:  u.Username,
				Email: u.Email,
				Role:  u.Role.String(),
			},
			Organization: organizations,
			CurrentOrgId: u.GetCurrentOrganizationID(),
		}, nil

	})
}
