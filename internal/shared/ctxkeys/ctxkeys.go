package ctxkeys

import "context"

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
