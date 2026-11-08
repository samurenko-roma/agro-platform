package commands

import "errors"

var (
	ErrInvalidCommandType    = errors.New("invalid command type")
	ErrMissingOrganizationID = errors.New("organization_id is required")
	ErrMissingUserID         = errors.New("user_id is required")
	ErrCommandNotFound       = errors.New("command handler not found")
)
