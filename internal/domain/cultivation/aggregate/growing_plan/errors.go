package growingplan

import "errors"

var (
	ErrOwnerRequired = errors.New("growing plan: owner is required")
	ErrItemRequired  = errors.New("growing plan: item is required")
	ErrNameRequired  = errors.New("growing plan: name is required")

	ErrStageIDRequired      = errors.New("growing plan: stage id is required")
	ErrStageNameRequired    = errors.New("growing plan: stage name is required")
	ErrInvalidStageOrder    = errors.New("growing plan: stage order must be >= 0")
	ErrInvalidStageType     = errors.New("growing plan: invalid stage type")
	ErrInvalidStageOffset   = errors.New("growing plan: stage offset must be >= 0")
	ErrInvalidStageDuration = errors.New("growing plan: stage duration must be >= 0")
	ErrStageNotFound        = errors.New("growing plan: stage not found")
	ErrStageOrderConflict   = errors.New("growing plan: stage order conflict")
	ErrStageIDConflict      = errors.New("growing plan: stage id conflict")

	ErrOperationIDRequired   = errors.New("growing plan: operation id is required")
	ErrOperationNameRequired = errors.New("growing plan: operation name is required")

	ErrInvalidResourceType   = errors.New("growing plan: invalid resource type")
	ErrResourceNameRequired  = errors.New("growing plan: resource name is required")
	ErrResourceUnitRequired  = errors.New("growing plan: resource unit is required")
	ErrInvalidResourceAmount = errors.New("growing plan: resource amount must be >= 0")

	ErrInvalidRecurrence = errors.New("growing plan: invalid recurrence")

	ErrAlreadyArchived = errors.New("growing plan: already archived")
)
