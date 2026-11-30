package stockitem

type Unit string

const (
	UnitKG   Unit = "KG"
	UnitL    Unit = "L"
	UnitPCS  Unit = "PCS"
	UnitPACK Unit = "PACK"
	UnitM    Unit = "M"
	UnitTON  Unit = "TON"
)

func (u Unit) IsValid() bool {
	switch u {
	case UnitKG, UnitL, UnitPCS, UnitPACK, UnitM, UnitTON:
		return true
	}
	return false
}
