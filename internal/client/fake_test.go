package client

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	simdefs "github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// northSea is a radius-500 body whose northern hemisphere (y > 0.1) is water.
func northSea(dir mathx.Vec3) (float64, bool) { return 500, dir.Norm().Y > 0.1 }

func TestFakeUnits(t *testing.T) {
	slots := fakeSlots(500, northSea)
	real := []protocol.UnitState{{ID: 1}, {ID: 2}}
	a := fakeUnits(simdefs.Catalog(), slots, 10, 1, northSea, slices.Clone(real))
	if len(a) != 502 {
		t.Fatalf("got %d units, want 502", len(a))
	}
	if !slices.IsSortedFunc(a, func(x, y protocol.UnitState) int { return int(x.ID) - int(y.ID) }) {
		t.Fatal("snapshot units not sorted by ID after adding fakes")
	}
	chassis, owners := map[protocol.Chassis]bool{}, map[protocol.PlayerID]bool{}
	byID := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range fakeDefs() {
		byID[d.ID] = d
	}
	for i := range simdefs.All { // fakes borrow real defs (I2)
		byID[simdefs.All[i].ID] = simdefs.Info(&simdefs.All[i])
	}
	for _, u := range a[2:] {
		d, ok := byID[u.Def]
		if !ok {
			t.Fatalf("fake unit %d has unknown def %q", u.ID, u.Def)
		}
		chassis[d.Chassis], owners[u.Owner] = true, true
		want := 500.0
		switch d.Chassis {
		case protocol.ChassisCone:
			want += fakeAirAltitude
		case protocol.ChassisOrbital:
			want += fakeOrbitAltitude
		}
		if math.Abs(u.Pos.Len()-want) > 1e-9 {
			t.Fatalf("fake unit %d at radius %v, want %v", u.ID, u.Pos.Len(), want)
		}
	}
	if len(chassis) != numChassis || len(owners) != 2 {
		t.Errorf("fakes cover %d chassis and %d owners, want %d and 2", len(chassis), len(owners), numChassis)
	}
	b := fakeUnits(simdefs.Catalog(), slots, 10, 1, northSea, nil)
	if !reflect.DeepEqual(a[2:], b) {
		t.Error("fakeUnits is not deterministic")
	}
	c := fakeUnits(simdefs.Catalog(), slots, 11, 1, northSea, nil)
	if c[0].Pos == b[0].Pos || c[2].Pos == b[2].Pos || c[4].Pos != b[4].Pos {
		t.Error("mobile fakes (land, air) should move between ticks and structures should not")
	}
}

// Naval fakes stand on water and land fakes (units and structures) on land,
// at every tick of their sway.
func TestFakeUnitsLayers(t *testing.T) {
	slots := fakeSlots(600, northSea)
	seen := map[protocol.Layer]int{}
	for _, tick := range []uint64{0, 37, 150, 400, 999} {
		for _, u := range fakeUnits(simdefs.Catalog(), slots, tick, 1, northSea, nil) {
			_, water := northSea(u.Pos)
			seen[u.Layer]++
			if !layerFits(u.Layer, water) {
				t.Fatalf("tick %d: fake %d (layer %v) on water=%v", tick, u.ID, u.Layer, water)
			}
		}
	}
	if seen[protocol.LayerNaval] == 0 || seen[protocol.LayerLand] == 0 || seen[protocol.LayerAir] == 0 {
		t.Fatalf("layers covered: %v", seen)
	}
	// The check can fail: unconstrained lattice points put naval fakes on land.
	onLand := 0
	for i := 0; i < 600; i++ {
		if _, w := northSea(fibonacci(i, 600)); fakeLayer(fakeChassis(i)) == protocol.LayerNaval && !w {
			onLand++
		}
	}
	if onLand == 0 {
		t.Fatal("test terrain too easy: the plain lattice already puts every naval fake on water")
	}
	// Homes are distinct.
	for i := range slots {
		for j := i + 1; j < len(slots); j++ {
			if slots[i] == slots[j] {
				t.Fatalf("fakes %d and %d share a home", i, j)
			}
		}
	}
}

func TestFakeSlotsFallback(t *testing.T) {
	// No water at all: naval fakes keep their lattice point instead of hanging.
	allLand := func(mathx.Vec3) (float64, bool) { return 500, false }
	slots := fakeSlots(60, allLand)
	if len(slots) != 60 {
		t.Fatalf("got %d slots, want 60", len(slots))
	}
}
