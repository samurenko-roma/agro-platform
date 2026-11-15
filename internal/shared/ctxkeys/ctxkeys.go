package ctxkeys

import (
	"context"

	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

type Key string

const (
	OrganizationID Key = "organization_id"
	UserID         Key = "user_id"
)

// FromContext — обёртка для удобства.
func FromContext(ctx context.Context, k Key) (string, bool) {
	v, ok := ctx.Value(k).(string)
	return v, ok
}

func OrgIDFromCtx(ctx context.Context) (vo.ID, error) {
	v, ok := FromContext(ctx, OrganizationID)
	if !ok || v == "" {
		return "", ErrMissingOrganizationID
	}
	return vo.ID(v), nil
}
