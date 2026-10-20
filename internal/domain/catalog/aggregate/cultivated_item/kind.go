package cultivateditem

type Kind string

const (
	KindPlant    Kind = "PLANT"
	KindMushroom Kind = "MUSHROOM"
	KindAnimal   Kind = "ANIMAL"
)

func (k Kind) IsValid() bool {
	switch k {
	case KindPlant, KindMushroom, KindAnimal:
		return true
	}
	return false
}

func (k Kind) String() string {
	return string(k)
}
