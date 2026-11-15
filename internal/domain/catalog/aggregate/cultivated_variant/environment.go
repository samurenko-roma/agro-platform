package cultivatedvariant

import vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"

// EnvironmentTolerance — толерантность сорта.
//
// На MVP — только Temperature/Humidity. PH/EC/CO2 вернём в MVP.
type EnvironmentTolerance struct {
	Temperature *vo.Range `json:"Temperature,omitempty"`
	Humidity    *vo.Range `json:"Humidity,omitempty"`
}
