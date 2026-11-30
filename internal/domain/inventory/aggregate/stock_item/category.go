package stockitem

type Category string

const (
	CategorySeeds       Category = "SEEDS"
	CategoryFertilizers Category = "FERTILIZERS"
	CategoryPesticides  Category = "PESTICIDES"
	CategoryEquipment   Category = "EQUIPMENT"
	CategoryHarvest     Category = "HARVEST"
	CategoryOther       Category = "OTHER"
)

func (c Category) IsValid() bool {
	switch c {
	case CategorySeeds, CategoryFertilizers, CategoryPesticides,
		CategoryEquipment, CategoryHarvest, CategoryOther:
		return true
	}
	return false
}
