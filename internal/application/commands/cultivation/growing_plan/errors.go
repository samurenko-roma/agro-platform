package growingplan

import "errors"

var (
	ErrGrowingPlanArchived = errors.New("growing plan is archived")
	ErrNameRequired        = errors.New("growing plan: name is required")
)
