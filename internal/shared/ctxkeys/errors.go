package ctxkeys

import "errors"

var (
	ErrMissingOrganizationID = errors.New("organization_id is required")
	ErrMissingUserID         = errors.New("user_id is required")
)
