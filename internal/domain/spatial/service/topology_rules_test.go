package service_test

import (
	"testing"

	pu "github.com/samurenkoroma/agro-platform/internal/domain/spatial/aggregate/production_unit"
	"github.com/samurenkoroma/agro-platform/internal/domain/spatial/service"
)

func TestDefaultTopology_CanAttach_AllowedPairs(t *testing.T) {
	topo := service.DefaultTopology{}
	allowed := []struct{ parent, child pu.ProductionUnitType }{
		{pu.Field, pu.Block},
		{pu.Field, pu.Plot},
		{pu.Plot, pu.Block},
		{pu.Block, pu.Bed},
		{pu.Bed, pu.Row},
		{pu.Greenhouse, pu.GreenhouseZone},
		{pu.GreenhouseZone, pu.Bed},
		{pu.GreenhouseZone, pu.NFTChannel},
		{pu.GreenhouseZone, pu.SubstrateBag},
		{pu.Rack, pu.Shelf},
		{pu.Shelf, pu.Slot},
		{pu.Shelf, pu.Pot},
		{pu.Shelf, pu.Tray},
		{pu.NFTChannel, pu.Slot},
		{pu.Container, pu.Pot},
		{pu.Container, pu.Slot},
		{pu.Container, pu.Tray},
		{pu.Container, pu.SubstrateBag},
		{pu.Paddock, pu.Cage},
	}
	for _, c := range allowed {
		if !topo.CanAttach(c.parent, c.child) {
			t.Errorf("expected %s -> %s to be allowed", c.parent, c.child)
		}
	}
}

func TestDefaultTopology_CanAttach_DisallowedPairs(t *testing.T) {
	topo := service.DefaultTopology{}
	disallowed := []struct{ parent, child pu.ProductionUnitType }{
		{pu.Field, pu.Slot},
		{pu.Bed, pu.Field},
		{pu.Shelf, pu.Field},
		{pu.Reservoir, pu.Bed},
		{pu.Container, pu.Bed},
		{pu.Storage, pu.Shelf},
		{pu.Reservoir, pu.Slot},
		{pu.Cage, pu.Slot},   // Cage — лист
		{pu.Paddock, pu.Bed}, // нельзя мешать животноводство и растениеводство
	}
	for _, c := range disallowed {
		if topo.CanAttach(c.parent, c.child) {
			t.Errorf("expected %s -> %s to be disallowed", c.parent, c.child)
		}
	}
}

func TestDefaultTopology_CanBeRoot(t *testing.T) {
	topo := service.DefaultTopology{}
	roots := []pu.ProductionUnitType{
		pu.Field, pu.Greenhouse, pu.Rack, pu.VerticalTower,
		pu.Paddock, pu.Reservoir, pu.Storage, pu.Container,
	}
	for _, r := range roots {
		if !topo.CanBeRoot(r) {
			t.Errorf("expected %s to be a valid root", r)
		}
	}
	nonRoots := []pu.ProductionUnitType{
		pu.Plot, pu.Block, pu.Bed, pu.Row, pu.GreenhouseZone,
		pu.Shelf, pu.Slot, pu.Pot, pu.Tray, pu.NFTChannel,
		pu.DWCTank, pu.AeroChamber, pu.Cage, pu.SubstrateBag,
	}
	for _, r := range nonRoots {
		if topo.CanBeRoot(r) {
			t.Errorf("expected %s to NOT be a valid root", r)
		}
	}
}
