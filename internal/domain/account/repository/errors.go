package repository

import "errors"

var (
	ErrMembershipNotFound   = errors.New("membership not found")
	ErrOrganizationNotFound = errors.New("organization not found")
	ErrUserNotFound         = errors.New("user not found")
)
