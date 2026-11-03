package cultivateditem_test

import (
	"testing"

	ci "github.com/samurenkoroma/agro-platform/internal/domain/catalog/aggregate/cultivated_item"
)

func TestCategory_IsValidFor(t *testing.T) {
	cases := []struct {
		category ci.Category
		kind     ci.Kind
		want     bool
	}{
		{ci.Vegetable, ci.KindPlant, true},
		{ci.Tree, ci.KindPlant, true},
		{ci.Vegetable, ci.KindAnimal, false},
		{ci.Cattle, ci.KindAnimal, true},
		{ci.Poultry, ci.KindAnimal, true},
		{ci.Cattle, ci.KindPlant, false},
		{ci.EdibleMushroom, ci.KindMushroom, true},
		{ci.MedicinalMushroom, ci.KindMushroom, true},
		{ci.EdibleMushroom, ci.KindPlant, false},
		{ci.Category("UNKNOWN"), ci.KindPlant, false},
		{ci.Category(""), ci.KindPlant, false},
	}
	for _, c := range cases {
		if got := c.category.IsValidFor(c.kind); got != c.want {
			t.Errorf("IsValidFor(%s, %s): got %v, want %v", c.category, c.kind, got, c.want)
		}
	}
}
