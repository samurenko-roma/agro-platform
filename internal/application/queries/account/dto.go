package account

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

type UserOrganizationInfo struct {
	OrganizationID   string       `json:"id"`
	OrganizationName string       `json:"name"`
	Role             string       `json:"role"`
	RoleName         string       `json:"roleName"`
	Location         *vo.Geometry `json:"location,omitempty"` // Point(4326)
}
