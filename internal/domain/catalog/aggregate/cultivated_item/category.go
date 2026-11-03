package cultivateditem

type Category string

const (
	// ========== PLANT ==========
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

	// ========== ANIMAL ==========
	Cattle  Category = "CATTLE"  // КРС
	Poultry Category = "POULTRY" // птица
	Rabbit  Category = "RABBIT"  // кролики
	Sheep   Category = "SHEEP"   // овцы/козы
	Pig     Category = "PIG"     // свиньи
	Bee     Category = "BEE"     // пчёлы
	Fish    Category = "FISH"    // рыба (аквакультура)

	// ========== MUSHROOM ==========
	EdibleMushroom    Category = "EDIBLE"    // съедобный
	MedicinalMushroom Category = "MEDICINAL" // лекарственный
)

var plantCategories = map[Category]bool{
	Vegetable: true, Fruit: true, Berry: true, Leafy: true, Root: true,
	Cereal: true, Legume: true, Herb: true, Microgreen: true,
	Flower: true, Tree: true,
}

var animalCategories = map[Category]bool{
	Cattle: true, Poultry: true, Rabbit: true,
	Sheep: true, Pig: true, Bee: true, Fish: true,
}

var mushroomCategories = map[Category]bool{
	EdibleMushroom: true, MedicinalMushroom: true,
}

// IsValidFor проверяет, что категория применима к данному Kind.
func (c Category) IsValidFor(kind Kind) bool {
	switch kind {
	case KindPlant:
		return plantCategories[c]
	case KindAnimal:
		return animalCategories[c]
	case KindMushroom:
		return mushroomCategories[c]
	}
	return false
}
