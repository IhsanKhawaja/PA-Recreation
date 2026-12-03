package client

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestFakeUnits(t *testing.T) {
	surf := func(mathx.Vec3) float64 { return 500 }
	real := []protocol.UnitState{{ID: 1}, {ID: 2}}
	a := fakeUnits(500, 10, 1, surf, slices.Clone(real))
	if len(a) != 502 {
		t.Fatalf("got %d units, want 502", len(a))
	}
	if !slices.IsSortedFunc(a, func(x, y protocol.UnitState) int { return int(x.ID) - int(y.ID) }) {
		t.Fatal("snapshot units not sorted by ID after adding fakes")
	}
	chassis, owners := map[protocol.Chassis]bool{}, map[protocol.PlayerID]bool{}
	defs := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range fakeDefs() {
		defs[d.ID] = d
	}
	for _, u := range a[2:] {
		d, ok := defs[u.Def]
		if !ok {
			t.Fatalf("fake unit %d has unknown def %q", u.ID, u.Def)
		}
		chassis[d.Chassis], owners[u.Owner] = true, true
		want := 500.0
		if d.Chassis == protocol.ChassisCone {
			want += fakeAirAltitude
		}
		if math.Abs(u.Pos.Len()-want) > 1e-9 {
			t.Fatalf("fake unit %d at radius %v, want %v", u.ID, u.Pos.Len(), want)
		}
	}
	if len(chassis) != numChassis || len(owners) != 2 {
		t.Errorf("fakes cover %d chassis and %d owners, want %d and 2", len(chassis), len(owners), numChassis)
	}
	b := fakeUnits(500, 10, 1, surf, nil)
	if !reflect.DeepEqual(a[2:], b) {
		t.Error("fakeUnits is not deterministic")
	}
	c := fakeUnits(500, 11, 1, surf, nil)
	if c[0].Pos == b[0].Pos || c[4].Pos != b[4].Pos {
		t.Error("mobile fakes should drift between ticks and structures should not")
	}
}
