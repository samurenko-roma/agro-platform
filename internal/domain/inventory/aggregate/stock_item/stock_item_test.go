package stockitem_test

import (
	"testing"

	si "github.com/samurenkoroma/agro-platform/internal/domain/inventory/aggregate/stock_item"
	vo "github.com/samurenkoroma/agro-platform/internal/domain/shared/valueobject"
)

var ownerID = vo.NewID()

func newItem(t *testing.T) *si.StockItem {
	t.Helper()
	item, err := si.New(ownerID, "Нитрофоска", si.CategoryFertilizers, si.KindPurchased, 100, si.UnitKG)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	item.PullEvents()
	return item
}

func TestNew_Defaults(t *testing.T) {
	item, err := si.New(ownerID, "Семена", si.CategorySeeds, si.KindPurchased, 10, si.UnitPACK)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if item.ID.IsZero() {
		t.Error("ID should be set")
	}
	if item.Quantity != 10 {
		t.Errorf("Quantity: got %v, want 10", item.Quantity)
	}
	events := item.PullEvents()
	if len(events) != 1 || events[0].EventType() != si.EventCreated {
		t.Fatalf("expected EventCreated, got %v", events)
	}
}

func TestNew_Validation(t *testing.T) {
	cases := []struct {
		name     string
		owner    vo.ID
		itemName string
		quantity float64
		wantErr  error
	}{
		{"empty owner", "", "X", 1, si.ErrOwnerRequired},
		{"empty name", ownerID, "", 1, si.ErrNameRequired},
		{"negative qty", ownerID, "X", -1, si.ErrInvalidQuantity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := si.New(c.owner, c.itemName, si.CategoryOther, si.KindPurchased, c.quantity, si.UnitPCS)
			if err != c.wantErr {
				t.Errorf("got %v, want %v", err, c.wantErr)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	item := newItem(t)
	if err := item.Add(50); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if item.Quantity != 150 {
		t.Errorf("Quantity: got %v, want 150", item.Quantity)
	}
	events := item.PullEvents()
	if len(events) != 1 || events[0].EventType() != si.EventAdded {
		t.Fatalf("expected EventAdded, got %v", events)
	}
}

func TestAdd_InvalidAmount(t *testing.T) {
	item := newItem(t)
	if err := item.Add(0); err != si.ErrInvalidQuantity {
		t.Errorf("got %v, want ErrInvalidQuantity", err)
	}
	if err := item.Add(-5); err != si.ErrInvalidQuantity {
		t.Errorf("got %v, want ErrInvalidQuantity", err)
	}
}

func TestWriteOff(t *testing.T) {
	item := newItem(t)
	if err := item.WriteOff(30); err != nil {
		t.Fatalf("WriteOff: %v", err)
	}
	if item.Quantity != 70 {
		t.Errorf("Quantity: got %v, want 70", item.Quantity)
	}
	events := item.PullEvents()
	if len(events) != 1 || events[0].EventType() != si.EventWrittenOff {
		t.Fatalf("expected EventWrittenOff, got %v", events)
	}
}

func TestWriteOff_Insufficient(t *testing.T) {
	item := newItem(t)
	if err := item.WriteOff(200); err != si.ErrInsufficientQuantity {
		t.Errorf("got %v, want ErrInsufficientQuantity", err)
	}
}

func TestWriteOff_InvalidAmount(t *testing.T) {
	item := newItem(t)
	if err := item.WriteOff(0); err != si.ErrInvalidQuantity {
		t.Errorf("got %v, want ErrInvalidQuantity", err)
	}
}

func TestAdjust(t *testing.T) {
	item := newItem(t)
	if err := item.Adjust(42); err != nil {
		t.Fatalf("Adjust: %v", err)
	}
	if item.Quantity != 42 {
		t.Errorf("Quantity: got %v, want 42", item.Quantity)
	}
	events := item.PullEvents()
	if len(events) != 1 || events[0].EventType() != si.EventAdjusted {
		t.Fatalf("expected EventAdjusted, got %v", events)
	}
}

func TestAdjust_InvalidQuantity(t *testing.T) {
	item := newItem(t)
	if err := item.Adjust(-1); err != si.ErrInvalidQuantity {
		t.Errorf("got %v, want ErrInvalidQuantity", err)
	}
}

func TestArchive(t *testing.T) {
	item := newItem(t)
	if err := item.Archive(); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if item.ArchivedAt == nil {
		t.Error("ArchivedAt should be set")
	}
}

func TestArchive_Twice_ReturnsError(t *testing.T) {
	item := newItem(t)
	_ = item.Archive()
	if err := item.Archive(); err != si.ErrAlreadyArchived {
		t.Errorf("got %v, want ErrAlreadyArchived", err)
	}
}
