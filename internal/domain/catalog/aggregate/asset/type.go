package asset

type Type string

const (
	TypeEquipment  Type = "EQUIPMENT"
	TypeMachinery  Type = "MACHINERY"
	TypeConsumable Type = "CONSUMABLE"
	TypeSparePart  Type = "SPARE_PART"
	TypeTool       Type = "TOOL"
)

func (t Type) IsValid() bool {
	switch t {
	case TypeEquipment, TypeMachinery, TypeConsumable, TypeSparePart, TypeTool:
		return true
	}
	return false
}
