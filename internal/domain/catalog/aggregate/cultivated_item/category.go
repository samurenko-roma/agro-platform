package cultivateditem

type Category string

const (
	Vegetable  Category = "VEGETABLE"
	Fruit      Category = "FRUIT"
	Berry      Category = "BERRY"
	Leafy      Category = "LEAFY"
	Root       Category = "ROOT"
	Cereal     Category = "CEREAL"
	Legume     Category = "LEGUME"
	Herb       Category = "HERB"
	Microgreen Category = "MICROGREEN"
	Flower     Category = "FLOWER"
	Tree       Category = "TREE"
)

func (c Category) IsValid() bool {
	switch c {
	case Vegetable, Fruit, Berry, Leafy, Root, Cereal, Legume, Herb, Microgreen, Flower, Tree:
		return true
	}
	return false
}
