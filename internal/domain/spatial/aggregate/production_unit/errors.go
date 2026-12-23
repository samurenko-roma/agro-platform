package productionunit

import "errors"

var (
	ErrInvalidHierarchy      = errors.New("invalid hierarchy")
	ErrAlreadyHasParent      = errors.New("unit already has parent")
	ErrInvalidCode           = errors.New("invalid code")
	ErrAlreadyArchived       = errors.New("production unit already archived")
	ErrParentNotFound        = errors.New("parent production unit not found")
	ErrParentArchived        = errors.New("parent production unit is archived")
	ErrCrossOwner            = errors.New("parent belongs to another owner")
	ErrTopologyRulesRequired = errors.New("topology rules are required")
	ErrInvalidType           = errors.New("invalid production unit type")
	ErrInvalidLocation       = errors.New("invalid production unit location")
)
