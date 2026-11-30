package material

type Type string

const (
	TypeFertilizer    Type = "FERTILIZER"
	TypePesticide     Type = "PESTICIDE"
	TypeSubstrate     Type = "SUBSTRATE"
	TypeSoilAmendment Type = "SOIL_AMENDMENT"
	TypeSeedLot       Type = "SEED_LOT"
	TypeFeed          Type = "FEED"
	TypeMedicine      Type = "MEDICINE"
	TypePackaging     Type = "PACKAGING"
	TypeBiological    Type = "BIOLOGICAL"
	TypeOther         Type = "OTHER"
)

func (t Type) IsValid() bool {
	switch t {
	case TypeFertilizer, TypePesticide, TypeSubstrate, TypeSoilAmendment,
		TypeSeedLot, TypeFeed, TypeMedicine, TypePackaging, TypeBiological, TypeOther:
		return true
	}
	return false
}
