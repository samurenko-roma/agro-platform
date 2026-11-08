package queries

import "errors"

var (
	ErrInvalidQueryType      = errors.New("invalid query type")
	ErrMissingOrganizationID = errors.New("organization_id is required")
	ErrMissingUserID         = errors.New("user_id is required")
)
