package cultivatedvariant

type VariantType string

const (
	VariantTypeVariety VariantType = "VARIETY"
	VariantTypeBreed   VariantType = "BREED"
	VariantTypeStrain  VariantType = "STRAIN"
)

func (v VariantType) IsValid() bool {
	switch v {
	case VariantTypeVariety, VariantTypeBreed, VariantTypeStrain:
		return true
	}
	return false
}

func (v VariantType) String() string {
	return string(v)
}
