package cultivatedvariant

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

type EnvironmentTolerance struct {
	Temperature *vo.Range
	Humidity    *vo.Range
	PH          *vo.Range
	EC          *vo.Range
	CO2         *vo.Range
}

func (e EnvironmentTolerance) Validate() error {
	// Min <= Max для каждой пары
	return nil
}
