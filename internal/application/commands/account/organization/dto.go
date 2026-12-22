package organization

import (
	"github.com/samurenkoroma/agro-platform/internal/application/queries/account"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
	"github.com/samurenkoroma/agro-platform/internal/infrastructure/jwt"
)

type CreateCommand struct {
	Name     string       `json:"name" validate:"required"`
	Location *vo.Geometry `json:"location,omitempty"` // Point(4326)
}
type UserOrganizationInfo struct {
	OrganizationID   string       `json:"id"`
	OrganizationName string       `json:"name"`
	Role             string       `json:"role"`
	RoleName         string       `json:"roleName"`
	Location         *vo.Geometry `json:"location,omitempty"` // Point(4326)
}

type SwitchCommand struct {
	OrganizationID string `json:"organization_id"`
}

type SwitchOrganizationResult struct {
	TokenPair  *jwt.TokenPair               `json:"tokenPair"`
	CurrentOrg account.UserOrganizationInfo `json:"currentOrg"`
}
