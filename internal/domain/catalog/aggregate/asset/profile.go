package asset

type Profile interface {
	AssetType() Type
	Validate() error
}

type EquipmentProfile struct {
	EquipmentType    string         `json:"equipmentType"`
	Specifications   map[string]any `json:"specifications,omitempty"`
	Unit             string         `json:"unit"`
	WarrantyMonths   *int           `json:"warrantyMonths,omitempty"`
	ServiceLifeYears *int           `json:"serviceLifeYears,omitempty"`
}

func (EquipmentProfile) AssetType() Type { return TypeEquipment }
func (p EquipmentProfile) Validate() error {
	if p.EquipmentType == "" {
		return ErrEquipmentTypeRequired
	}
	return nil
}

type MachineryProfile struct {
	MachineryType        string         `json:"machineryType"`
	Model                *string        `json:"model,omitempty"`
	Year                 *int           `json:"year,omitempty"`
	SerialNumber         *string        `json:"serialNumber,omitempty"`
	Specifications       map[string]any `json:"specifications,omitempty"`
	ServiceIntervalHours *int           `json:"serviceIntervalHours,omitempty"`
	WarrantyMonths       *int           `json:"warrantyMonths,omitempty"`
}

func (MachineryProfile) AssetType() Type { return TypeMachinery }
func (p MachineryProfile) Validate() error {
	if p.MachineryType == "" {
		return ErrMachineryTypeRequired
	}
	return nil
}

type ConsumableProfile struct {
	ConsumableType string         `json:"consumableType"`
	Specifications map[string]any `json:"specifications,omitempty"`
	Unit           string         `json:"unit"`
}

func (ConsumableProfile) AssetType() Type { return TypeConsumable }
func (p ConsumableProfile) Validate() error {
	if p.ConsumableType == "" {
		return ErrConsumableTypeRequired
	}
	return nil
}

type SparePartProfile struct {
	PartNumber     string   `json:"partNumber"`
	CompatibleWith []string `json:"compatibleWith,omitempty"`
	Unit           string   `json:"unit"`
}

func (SparePartProfile) AssetType() Type { return TypeSparePart }
func (p SparePartProfile) Validate() error {
	if p.PartNumber == "" {
		return ErrPartNumberRequired
	}
	return nil
}

type ToolProfile struct {
	ToolType       string         `json:"toolType"`
	Specifications map[string]any `json:"specifications,omitempty"`
	Unit           string         `json:"unit"`
}

func (ToolProfile) AssetType() Type { return TypeTool }
func (p ToolProfile) Validate() error {
	if p.ToolType == "" {
		return ErrToolTypeRequired
	}
	return nil
}
