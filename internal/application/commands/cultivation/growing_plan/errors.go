package growingplan

import "errors"

var (
	ErrGrowingPlanNotFound = errors.New("growing plan not found")
	ErrGrowingPlanArchived = errors.New("growing plan is archived")
	ErrNameRequired        = errors.New("growing plan: name is required")
)
