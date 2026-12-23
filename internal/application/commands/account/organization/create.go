package organization

import (
	"context"

	"github.com/samurenkoroma/agro-platform/internal/application/commands"
	"github.com/samurenkoroma/agro-platform/internal/application/uow"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/organization"
	"github.com/samurenkoroma/agro-platform/internal/domain/account/aggregate/user"
	domain "github.com/samurenkoroma/agro-platform/internal/domain/account/repository"
	loc "github.com/samurenkoroma/agro-platform/internal/domain/weather/aggregate/location"
	wethP "github.com/samurenkoroma/agro-platform/internal/domain/weather/repository"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/repository/providers"
	"github.com/samurenkoroma/agro-platform/internal/shared/ctxkeys"
	"github.com/samurenkoroma/agro-platform/internal/shared/repository"
)

// Create
// @Summary Создать организацию
// @Description Создать организацию (ферму/хозяйство), пользователь становится владельцем
// @Tags account
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCommand true "Название организации"
// @Success 200 {object} response.SuccessResponse{data=UserOrganizationInfo}
// @Failure 400 {object} response.ErrResponse "VALIDATION_ERROR"
// @Router /api/commands/account.organization.create [post]
func (h *OrganizationHandler) Create(ctx context.Context, cmd any) (any, error) {
	c, ok := cmd.(*CreateCommand)
	if !ok {
		return nil, commands.ErrInvalidCommandType
	}

	// Получаем текущего пользователя из контекста
	userID, ok := ctxkeys.FromContext(ctx, ctxkeys.UserID)
	if !ok {
		return nil, user.ErrUnauthorized
	}

	return h.uow.Execute(ctx, providers.NewAccountProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
		authProvider, ok := provider.(domain.AccountProvider)
		if !ok {
			return nil, repository.ErrInvalidProviderType
		}

		userRepo := authProvider.Users()
		membershipRepo := authProvider.Memberships()
		orgRepo := authProvider.Organizations()

		// Получаем пользователя
		_, err := userRepo.FindByID(ctx, userID)
		if err != nil {
			return nil, err
		}

		newOrg, err := organization.NewSimpleOrganization(c.Name)
		if err != nil {
			return nil, err
		}

		if c.Location != nil {
			var location *loc.Location
			_, err = h.uow.Execute(ctx, providers.NewWeatherProvider, func(provider repository.RepositoryProvider, exec uow.Execution) (any, error) {
				p, ok := provider.(wethP.WeatherProvider)
				if !ok {
					return nil, repository.ErrInvalidProviderType
				}
				lat, lon, err := c.Location.PointCoords()
				if err != nil {
					return nil, err
				}
				location, err = p.Locations().FindOrCreateCell(ctx, lat, lon)
				if err != nil {
					return nil, err
				}
				return nil, nil
			})
			if err != nil {
				return nil, err
			}
			newOrg.SetLocation(location.ID, &location.Cell)
		}

		if err := orgRepo.Save(ctx, newOrg); err != nil {
			return nil, err
		}

		membership, err := organization.NewMembership(userID, newOrg.ID, organization.OrgRoleOwner)
		if err != nil {
			return nil, err
		}

		if err := membershipRepo.Save(ctx, membership); err != nil {
			return nil, err
		}

		exec.RegisterAggregate(newOrg)
		return UserOrganizationInfo{
			OrganizationID:   newOrg.ID,
			OrganizationName: newOrg.Name,
			Role:             string(membership.Role),
			RoleName:         membership.GetRoleName(),
			Location:         newOrg.Location,
		}, nil
	})
}
