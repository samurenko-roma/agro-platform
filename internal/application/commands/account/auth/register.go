package auth

import (
	"context"

	command "github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/queries/account/dto"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	account "github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/user"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/account/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// RegisterRequest запрос на регистрацию
type RegisterRequest struct {
	Email            string  `json:"email"`
	Username         string  `json:"username"`
	Password         string  `json:"password"`
	FirstName        string  `json:"first_name"`
	LastName         string  `json:"last_name"`
	Phone            string  `json:"phone"`
	OrganizationName *string `json:"organization_name,omitempty"`
}

// RegisterResponse ответ на регистрацию
type RegisterResponse struct {
	TokenPair    *jwt.TokenPair           `json:"tokenPair"`
	User         User                     `json:"user"`
	Organization dto.UserOrganizationInfo `json:"organization"`
}

// Register godoc
// @Summary Регистрация
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Данные регистрации"
// @Success 200 {object} response.SuccessResponse{data=RegisterResponse}
// @Failure 400 {object} response.ErrResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(ctx context.Context, payload any) (any, error) {
	cmd, ok := payload.(*RegisterRequest)
	if !ok {
		return nil, command.ErrInvalidCommandType
	}
	const defaultOrganizationName = "Моя ферма"
	orgName := defaultOrganizationName
	if cmd.OrganizationName != nil && *cmd.OrganizationName != "" {
		orgName = *cmd.OrganizationName
	}
	return h.uow.Execute(ctx, providers.NewAccountProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		authProvider, ok := provider.(domain.AccountProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		userRepo := authProvider.Users()
		orgRepo := authProvider.Organizations()
		membershipRepo := authProvider.Memberships()

		if existing, _ := userRepo.FindByEmail(ctx, cmd.Email); existing != nil {
			return nil, account.ErrUserAlreadyExists
		}
		if existing, _ := userRepo.FindByUsername(ctx, cmd.Username); existing != nil {
			return nil, account.ErrUserAlreadyExists
		}

		newUser, err := account.NewUser(
			cmd.Email, cmd.Username, cmd.Password,
			cmd.FirstName, cmd.LastName, cmd.Phone,
		)
		if err != nil {
			return nil, err
		}
		newUser.Role = account.RoleClient

		// 1. Организация — первой: на неё ссылаются и User, и Membership.
		newOrg, err := organization.NewSimpleOrganization(orgName)
		if err != nil {
			return nil, err
		}
		if err := orgRepo.Save(ctx, newOrg); err != nil {
			return nil, err
		}

		// 2. Пользователь — уже с проставленной текущей организацией
		// (FK на auth_organizations уже удовлетворён шагом 1).
		newUser.SetCurrentOrganization(newOrg.ID)
		if err := userRepo.Save(ctx, newUser); err != nil {
			return nil, err
		}

		// 3. Membership — последним: ссылается и на User, и на Organization,
		// оба уже должны существовать в БД к этому моменту.
		membership, err := organization.NewMembership(newUser.ID, newOrg.ID, organization.OrgRoleOwner)
		if err != nil {
			return nil, err
		}
		if err := membershipRepo.Save(ctx, membership); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(newUser)
		exec.RegisterAggregate(newOrg)

		tokenPair, err := h.jwtService.GenerateTokenPair(
			newUser.ID, newUser.Username, newUser.Email,
			string(newUser.Role), newOrg.ID, string(membership.Role),
		)
		if err != nil {
			return nil, err
		}

		return RegisterResponse{
			TokenPair: tokenPair,
			User: User{
				Id:    newUser.ID,
				Name:  newUser.Username,
				Email: newUser.Email,
				Role:  newUser.Role.String(),
			},
			Organization: dto.UserOrganizationInfo{
				OrganizationID:   newOrg.ID,
				OrganizationName: newOrg.Name,
				Role:             string(membership.Role),
				RoleName:         membership.GetRoleName(),
			}}, nil
	})

}
