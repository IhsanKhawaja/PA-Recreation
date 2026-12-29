package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/placement"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func buildFacing(u *Unit, def protocol.DefID, pos, facing mathx.Vec3, appendIt bool) protocol.Command {
	return protocol.Command{Player: u.Owner, Kind: protocol.CmdBuild, Units: []protocol.EntityID{u.ID},
		Body: u.Body, Pos: pos, Def: def, Append: appendIt, Facing: facing}
}

// A building stands the way its order says, from the hologram in the queue to
// the finished one, whatever length or tilt the direction came with.
func TestBuildingFacesAsOrdered(t *testing.T) {
	nan := math.NaN()
	for name, c := range map[string]struct {
		facing func(up, east mathx.Vec3) mathx.Vec3
		east   bool // else the default
	}{
		"turned":            {func(up, east mathx.Vec3) mathx.Vec3 { return east }, true},
		"long and tilted":   {func(up, east mathx.Vec3) mathx.Vec3 { return east.Add(up).Scale(40) }, true},
		"not turned":        {func(up, east mathx.Vec3) mathx.Vec3 { return mathx.Vec3{} }, false},
		"straight up":       {func(up, east mathx.Vec3) mathx.Vec3 { return up }, false},
		"not a number":      {func(up, east mathx.Vec3) mathx.Vec3 { return mathx.V3(nan, 0, 1) }, false},
		"without end":       {func(up, east mathx.Vec3) mathx.Vec3 { return mathx.V3(math.Inf(1), 0, 1) }, false},
		"next to no length": {func(up, east mathx.Vec3) mathx.Vec3 { return east.Scale(1e-200) }, false},
	} {
		w := New(DefaultConfig())
		allLand(w)
		u := commander(w, 0)
		up := nearDir(w, u.Pos.Norm(), 60) // a walk away: first only an order
		north := placement.DefaultFacing(up)
		east := north.Cross(up)
		want := north
		if c.east {
			want = east
		}
		w.Step([]protocol.Command{buildFacing(u, defs.EnergyPlant, up, c.facing(up, east), false)})
		q := findUnit(t, w, u.ID).OrderQueue
		if len(q) != 1 || q[0].Target != 0 || !q[0].Facing.ApproxEq(want, 1e-9) {
			t.Fatalf("%s: the order shows %+v, want a build facing %v", name, q, want)
		}
		if !stepUntil(w, 60*TickRate, func() bool { s := structuresOf(w, defs.EnergyPlant); return len(s) == 1 && s[0].Built >= 1 }) {
			t.Fatalf("%s: not built", name)
		}
		if f := structuresOf(w, defs.EnergyPlant)[0].Forward; !f.ApproxEq(want, 1e-9) {
			t.Errorf("%s: it faces %v, want %v", name, f, want)
		}
	}
}

func findUnit(t *testing.T, w *World, id protocol.EntityID) protocol.UnitState {
	t.Helper()
	for _, u := range w.Snapshot().Units {
		if u.ID == id {
			return u
		}
	}
	t.Fatalf("no unit %d", id)
	return protocol.UnitState{}
}

// What a factory makes comes out at its front.
func TestFactoryFrontIsItsExit(t *testing.T) {
	for k := range 8 {
		w := New(DefaultConfig())
		allLand(w)
		u := commander(w, 0)
		up := nearDir(w, u.Pos.Norm(), 40)
		north := placement.DefaultFacing(up)
		a := float64(k) * math.Pi / 4
		want := north.Scale(math.Cos(a)).Add(north.Cross(up).Scale(math.Sin(a)))
		w.Step([]protocol.Command{buildFacing(u, defs.VehicleFactory, up, want, false)})
		if !stepUntil(w, 120*TickRate, func() bool { s := structuresOf(w, defs.VehicleFactory); return len(s) == 1 && s[0].Built >= 1 }) {
			t.Fatal("not built")
		}
		f := structuresOf(w, defs.VehicleFactory)[0]
		w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{f.ID}, Def: defs.VehicleTank, Count: 1}})
		if !stepUntil(w, 120*TickRate, func() bool { return len(structuresOf(w, defs.VehicleTank)) == 1 }) {
			t.Fatal("no tank")
		}
		tank := structuresOf(w, defs.VehicleTank)[0]
		if out := tank.Pos.Sub(f.Pos).ProjectOnPlane(up).Norm(); out.Dot(want) < 0.99 {
			t.Errorf("front %d: the tank came out %.0f degrees off it", k, math.Acos(out.Dot(want))*180/math.Pi)
		}
	}
}

// A line given at once is built one after the other by everybody who has it,
// each building with its own front.
func TestLineOfBuildings(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	u := commander(w, 0)
	fab := w.SpawnUnit(defs.Get(defs.VehicleFabricator), u.Owner, u.Body, nearDir(w, u.Pos.Norm(), -25))
	r := w.Bodies[0].Radius
	var cmds []protocol.Command
	var fronts []mathx.Vec3
	for i := range 6 {
		up := nearDir(w, u.Pos.Norm(), 30+float64(i)*13)
		front := nearDir(w, u.Pos.Norm(), 200).Sub(up).ProjectOnPlane(up).Norm()
		c := buildFacing(u, defs.DefenseTurret, up.Scale(r), front, i > 0)
		c.Units = append(c.Units, fab.ID)
		cmds, fronts = append(cmds, c), append(fronts, front)
	}
	w.Step(cmds)
	if len(fab.Orders) < 6 {
		t.Fatalf("%d orders, want 6", len(fab.Orders))
	}
	if !stepUntil(w, 400*TickRate, func() bool { return len(u.Orders) == 0 && len(fab.Orders) == 0 }) {
		t.Fatalf("still at it: %d and %d orders", len(u.Orders), len(fab.Orders))
	}
	towers := structuresOf(w, defs.DefenseTurret)
	if len(towers) != 6 {
		t.Fatalf("%d towers, want 6", len(towers))
	}
	for i, s := range towers {
		if s.Built < 1 || !s.Forward.ApproxEq(fronts[i], 1e-9) {
			t.Errorf("tower %d: built %.2f, faces %v, want %v", i, s.Built, s.Forward, fronts[i])
		}
	}
}

// Which way a building will face is state: two matches that differ in it have
// different hashes from the order on, and one that doesn't has the same.
func TestFacingIsHashed(t *testing.T) {
	run := func(turn float64) []uint64 {
		w := New(DefaultConfig())
		allLand(w)
		u := commander(w, 0)
		up := nearDir(w, u.Pos.Norm(), 60)
		north := placement.DefaultFacing(up)
		w.Step([]protocol.Command{buildFacing(u, defs.EnergyPlant, up, north.Scale(math.Cos(turn)).Add(north.Cross(up).Scale(math.Sin(turn))), false)})
		out := []uint64{w.Hash()}
		for range 600 {
			w.Step(nil)
		}
		return append(out, w.Hash())
	}
	a, b, c := run(1), run(1), run(1.0000001)
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("the same orders gave two states (%d)", i)
		}
		if a[i] == c[i] {
			t.Errorf("a turned building leaves the hash as it was (%d)", i)
		}
	}
}
