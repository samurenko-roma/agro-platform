package cultivateditem_test

import (
	"testing"

	ci "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
)

func TestCultivatedItem_New_CategoryKindMismatch_ReturnsError(t *testing.T) {
	_, err := ci.New("Корова", ci.KindAnimal, ci.Vegetable, "Bovidae")
	if err != ci.ErrInvalidCategory {
		t.Errorf("expected ErrInvalidCategory, got %v", err)
	}
}

func TestCultivatedItem_New_AnimalWithAnimalCategory_OK(t *testing.T) {
	item, err := ci.New("Корова", ci.KindAnimal, ci.Cattle, "Bovidae")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if item.Category != ci.Cattle {
		t.Errorf("category: got %s, want %s", item.Category, ci.Cattle)
	}
}
