package growingplan

type StageType string

const (
	StagePreparation StageType = "PREPARATION"
	StagePlanting    StageType = "PLANTING"
	StageCare        StageType = "CARE"
	StageHarvest     StageType = "HARVEST"
	StageOther       StageType = "OTHER"
)

func (t StageType) IsValid() bool {
	switch t {
	case StagePreparation, StagePlanting, StageCare, StageHarvest, StageOther:
		return true
	}
	return false
}

type ResourceType string

const (
	ResourceWater         ResourceType = "WATER"
	ResourceFertilizer    ResourceType = "FERTILIZER"
	ResourceSoilAmendment ResourceType = "SOIL_AMENDMENT"
	ResourceSeed          ResourceType = "SEED"
	ResourceFeed          ResourceType = "FEED"      // корм (животные)
	ResourceSubstrate     ResourceType = "SUBSTRATE" // субстрат (грибы)
	ResourceSpawn         ResourceType = "SPAWN"     // мицелий (грибы)
	ResourceMedicine      ResourceType = "MEDICINE"  // ветпрепараты (животные)
	ResourceBedding       ResourceType = "BEDDING"   // подстилка (животные)
	ResourceOther         ResourceType = "OTHER"
)

func (t ResourceType) IsValid() bool {
	switch t {
	case ResourceWater, ResourceFertilizer, ResourceSoilAmendment, ResourceSeed,
		ResourceFeed, ResourceSubstrate, ResourceSpawn, ResourceMedicine,
		ResourceBedding, ResourceOther:
		return true
	}
	return false
}
