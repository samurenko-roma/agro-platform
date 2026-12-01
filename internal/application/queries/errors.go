package queries

import "errors"

var (
	ErrInvalidQueryType = errors.New("invalid query type")
	ErrQueryNotFound    = errors.New("query not registered")

	ErrMissingOrganizationID = errors.New("organization_id is required")
	ErrMissingUserID         = errors.New("user_id is required")
)
