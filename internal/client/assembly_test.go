package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Every factory has a pad, but for the unit cannon, which throws what it makes.
func TestEveryFactoryHasAPad(t *testing.T) {
	for _, d := range defs.Catalog() {
		if d.Kind != protocol.DefStructure || len(d.Builds) == 0 || d.Holds > 0 {
			continue
		}
		if _, ok := buildPads[d.ID]; !ok {
			t.Errorf("%s has no build pad: nothing rises in it", d.ID)
		}
	}
}

// The way out starts at rest, never goes back, ends where it should, and its
// rate is its slope.
func TestWayOut(t *testing.T) {
	last := 0.0
	for i := range 1001 {
		x := float64(i) / 1000
		d, r := wayOut(x)
		if d < last || r < 0 {
			t.Fatalf("goes back at %v", x)
		}
		if x > 0.001 && x < 0.999 {
			a, _ := wayOut(x - 1e-5)
			b, _ := wayOut(x + 1e-5)
			if slope := (b - a) / 2e-5; math.Abs(slope-r) > 1e-3 {
				t.Fatalf("at %v the rate is %v, the slope %v", x, r, slope)
			}
		}
		last = d
	}
	if d, r := wayOut(0); d != 0 || r != 0 {
		t.Errorf("starts at %v with %v", d, r)
	}
	if d, r := wayOut(1); d != 1 || r != 0 {
		t.Errorf("ends at %v with %v", d, r)
	}
}

func TestAlong(t *testing.T) {
	way := []mathx.Vec3{{}, {X: 10}, {X: 10}, {X: 10, Z: 5}}
	if lengthOf(way) != 15 {
		t.Fatalf("length %v", lengthOf(way))
	}
	for dist, want := range map[float64]mathx.Vec3{-1: {}, 0: {}, 4: {X: 4}, 12: {X: 10, Z: 2}, 15: {X: 10, Z: 5}, 99: {X: 10, Z: 5}} {
		if at, _ := along(way, dist); at.Dist(want) > 1e-9 {
			t.Errorf("%v along: %v, want %v", dist, at, want)
		}
	}
}

// leavingApp is a client with one factory at the pole of a planet without
// ground, and a tank that comes out of it this tick, side in front of its gate.
func leavingApp(side float64) (*App, protocol.UnitState) {
	a := &App{cfg: Config{TickRate: 20}, catalog: map[protocol.DefID]protocol.DefInfo{}}
	for _, d := range defs.Catalog() {
		a.catalog[d.ID] = d
	}
	const r = 500.0
	fac := protocol.UnitState{ID: 1, Def: defs.VehicleFactory, Owner: 1, Layer: protocol.LayerLand, Body: 1, Pos: mathx.V3(0, r, 0), Forward: mathx.V3(0, 0, 1), Built: 1, Making: defs.VehicleTank, Made: 0.98}
	h := mathx.V3(math.Sin(side), 0, math.Cos(side))
	tank := protocol.UnitState{ID: 9, Def: defs.VehicleTank, Owner: 1, Layer: protocol.LayerLand, Body: 1, Pos: mathx.V3(0, r, 0).Add(h.Scale(23)).Norm().Scale(r), Forward: h, Built: 1}
	bodies := []protocol.BodyState{{ID: 1, Radius: r}}
	a.prev = protocol.Snapshot{Tick: 100, Bodies: bodies, Units: []protocol.UnitState{fac}}
	fac.Making, fac.Made = "", 0
	a.curr = protocol.Snapshot{Tick: 101, Bodies: bodies, Units: []protocol.UnitState{fac, tank}}
	a.noteLeaving(a.prev, a.curr)
	return a, tank
}

// A new tank is drawn on the pad first, drives out through the gate without a
// leap, and is where it really is within a few seconds, also when it came out
// behind the factory.
func TestLeavesThroughTheGate(t *testing.T) {
	for _, side := range []float64{0, math.Pi} {
		a, tank := leavingApp(side)
		if len(a.leavers) != 1 || a.leavers[0].from != 1 {
			t.Fatalf("leavers %+v", a.leavers)
		}
		dir := tank.Forward
		const speed = 10.0
		var last mathx.Vec3
		front := false
		ticks := 0
		for ; len(a.leavers) > 0; ticks++ {
			if ticks > 20*5 {
				t.Fatal("still not out after 5 s")
			}
			for k := range 3 {
				alpha := float64(k) / 3
				views := a.interpolateUnits(alpha, nil)
				at := views[1].ground
				if ticks == 0 && k == 0 {
					if d := at.Dist(mathx.V3(0, 500, 0.3*15)); d > 2.5 {
						t.Errorf("it starts %.1f from the pad", d)
					}
					if views[1].forming <= 0 {
						t.Error("solid from the start")
					}
				} else if d := at.Dist(last) * 60; d > 4.5*speed {
					t.Fatalf("side %v tick %d: it leaps at %.0f a second", side, ticks, d)
				}
				front = front || at.Z > 15 && math.Abs(at.X) < 6
				last = at
			}
			a.prev = a.curr
			a.curr.Tick++
			a.curr.Units = append([]protocol.UnitState(nil), a.curr.Units...)
			u := &a.curr.Units[1]
			u.Pos = u.Pos.Add(dir.Scale(speed / 20)).Norm().Scale(500)
			a.noteLeaving(a.prev, a.curr)
		}
		views := a.interpolateUnits(0.5, nil)
		if d := views[1].ground.Dist(last); d > 2 {
			t.Errorf("side %v: it leaps %.1f at the end", side, d)
		}
		if !front {
			t.Errorf("side %v: it never came through the gate", side)
		}
	}
}

// Only what a factory had in the works comes out of it: not a unit that comes
// into view beside it, or one that is thrown or teleported there.
func TestMadeAt(t *testing.T) {
	a, tank := leavingApp(0)
	fac := a.prev.Units
	if madeAt(&tank, fac, a.catalog) == nil {
		t.Fatal("the tank is from nowhere")
	}
	other, foe, far := tank, tank, tank
	other.Def, foe.Owner, far.Pos = defs.VehicleRaider, 2, mathx.V3(200, 450, 0)
	for name, u := range map[string]protocol.UnitState{"another def": other, "an enemy's": foe, "far away": far} {
		if madeAt(&u, fac, a.catalog) != nil {
			t.Errorf("%s came out of it", name)
		}
	}
}

// A hologram shows only as long as something is in the works, and not inside
// the unit that is still on the pad.
func TestMaking(t *testing.T) {
	a, _ := leavingApp(0)
	v := makeView(a.prev.Units[0], a.catalog[defs.VehicleFactory], mathx.V3(0, 500, 0), mathx.V3(0, 500, 0), mathx.V3(0, 0, 1))
	v.made = 0.5
	if _, _, ok := a.making(&v); ok {
		t.Error("a hologram inside the last tank")
	}
	a.leavers = nil
	low, ok := a.holoTop(&v)
	if !ok {
		t.Fatal("no hologram")
	}
	v.made = 1
	if high, _ := a.holoTop(&v); high.Y <= low.Y+1 {
		t.Errorf("it rises from %.1f to %.1f", low.Y, high.Y)
	}
	v.state.Making, v.made = "", 0
	if _, _, ok := a.making(&v); ok {
		t.Error("a hologram of nothing")
	}
}

// The sim throws units from where the model's muzzle is.
func TestCannonMuzzleMatchesTheSim(t *testing.T) {
	r := defs.Get(defs.UnitCannon).Radius
	bore := mathx.V3(0, math.Sin(defs.CannonRaised), math.Cos(defs.CannonRaised))
	for lod := range lookgen.NumLODs {
		m := lookgen.UnitCannon(lod)
		if len(m.Muzzles) != 1 {
			t.Fatalf("detail %d has %d muzzles", lod, len(m.Muzzles))
		}
		want := mathx.V3(0, defs.CannonPivot, 0).Add(bore.Scale(defs.CannonBarrel))
		if at := m.Muzzles[0].P.Scale(r); at.Dist(want) > 0.05 {
			t.Errorf("detail %d: the muzzle is at %v, the sim's at %v", lod, at, want)
		}
	}
	m := modelOf(defs.UnitCannon, protocol.ChassisCylinder)
	if p := m.rig[grpBarrel].pivot; math.Abs(p.Y*r-defs.CannonPivot) > 0.05 {
		t.Errorf("the barrel tips at %v", p)
	}
}

// Its barrel follows UnitState.Aim, whichever way the cannon was built.
func TestCannonBarrelFollowsItsAim(t *testing.T) {
	info := protocol.DefInfo{}
	for _, d := range defs.Catalog() {
		if d.ID == defs.UnitCannon {
			info = d
		}
	}
	s := protocol.UnitState{ID: 1, Def: defs.UnitCannon, Built: 1, Aim: mathx.V3(0.5, math.Sqrt(0.5), -0.5)}
	v := makeView(s, info, mathx.V3(0, 500, 0), mathx.V3(0, 500, 0), mathx.V3(1, 0, 0))
	v.aim = s.Aim
	views := []unitView{v}
	var st animState
	for range 30 {
		st.update(views, 1.0/60)
	}
	got := v.xform.applyDir(views[0].pose.group[grpBarrel].applyDir(gunRest(v.model, grpBarrel, raisedRest(defs.UnitCannon)))).Norm()
	if got.AngleTo(s.Aim) > 0.01 {
		t.Errorf("it points at %v, not %v", got, s.Aim)
	}
}
