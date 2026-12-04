package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet"
)

var (
	testTank  = &defs.Def{ID: "test_tank", Kind: protocol.DefUnit, Layer: protocol.LayerLand, Radius: 4, MaxHealth: 10, Speed: 20}
	testBoat  = &defs.Def{ID: "test_boat", Kind: protocol.DefUnit, Layer: protocol.LayerNaval, Radius: 4, MaxHealth: 10, Speed: 20}
	testPlane = &defs.Def{ID: "test_plane", Kind: protocol.DefUnit, Layer: protocol.LayerAir, Radius: 4, MaxHealth: 10, Speed: 40}
)

// clearUnits removes every unit (the starting commanders), so tests that
// measure one unit's movement are not disturbed by separation.
func clearUnits(w *World) {
	for len(w.Units) > 0 {
		w.removeUnit(w.Units[0].ID)
	}
}

// allLand turns every cell of the home planet to land and rebuilds its nav
// mesh, for tests where only geometry matters.
func allLand(w *World) *planet.Planet {
	b := w.Bodies[0]
	for i := range b.Terrain.Water {
		b.Terrain.Water[i] = false
	}
	b.Nav = nav.FromPlanet(b.Terrain)
	return b.Terrain
}

func move(w *World, u *Unit, pos mathx.Vec3, appendIt bool) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: u.Body, Pos: pos, Append: appendIt}})
}

// straightLand reports whether the great circle from a to b stays on land.
func straightLand(w *World, a, b mathx.Vec3) bool {
	pl := w.Bodies[0].Terrain
	n := int(a.AngleTo(b)/0.002) + 1
	for k := 0; k <= n; k++ {
		if pl.WaterAt(a.Slerp(b, float64(k)/float64(n))) {
			return false
		}
	}
	return true
}

// checkInvariants verifies the per-tick movement guarantees for u.
func checkInvariants(t *testing.T, w *World, u *Unit) {
	t.Helper()
	pl := w.Bodies[0].Terrain
	dir := u.Pos.Norm()
	if math.IsNaN(u.Pos.X+u.Pos.Y+u.Pos.Z) || math.IsNaN(u.Forward.X+u.Forward.Y+u.Forward.Z) {
		t.Fatalf("tick %d: NaN pos %v fwd %v", w.Tick(), u.Pos, u.Forward)
	}
	if math.Abs(u.Forward.Len()-1) > 1e-6 || math.Abs(u.Forward.Dot(dir)) > 1e-6 {
		t.Fatalf("tick %d: forward %v not a unit tangent", w.Tick(), u.Forward)
	}
	switch u.Layer {
	case protocol.LayerLand:
		if d := math.Abs(u.Pos.Len() - pl.HeightAt(dir)); d > 0.01 {
			t.Fatalf("tick %d: land unit %v off the ground", w.Tick(), d)
		}
	case protocol.LayerNaval:
		if d := math.Abs(u.Pos.Len() - pl.SeaLevel); d > 1e-9 {
			t.Fatalf("tick %d: naval unit %v off sea level", w.Tick(), d)
		}
	case protocol.LayerAir:
		if d := math.Abs(u.Pos.Len() - (math.Max(pl.HeightAt(dir), pl.SeaLevel) + u.Alt)); d > 0.01 {
			t.Fatalf("tick %d: air unit %v off altitude", w.Tick(), d)
		}
	}
	if u.Cell != pl.CellAt(dir) {
		t.Fatalf("tick %d: cached cell %d, want %d", w.Tick(), u.Cell, pl.CellAt(dir))
	}
}

// A land unit crosses its landmass and arrives on time.
func TestLandUnitArrives(t *testing.T) {
	w := New(DefaultConfig())
	pl := w.Bodies[0].Terrain
	cmd := w.Unit(w.Players[0].Commander)
	start := cmd.Pos.Norm()
	clearUnits(w) // test units spawn where the commander stood

	// Pick the farthest land cell (up to ~200 units away) with a straight land route.
	var target mathx.Vec3
	best := 0.0
	for i, c := range pl.Cells {
		d := start.AngleTo(c) * pl.Radius
		if pl.Water[i] || d > 200 || d <= best || !straightLand(w, start, c) {
			continue
		}
		target, best = c, d
	}
	if best < 100 {
		t.Fatalf("test setup: no straight land route >= 100 units (best %v)", best)
	}
	u := w.SpawnUnit(testTank, 1, 1, start)
	dist := best
	move(w, u, target.Scale(pl.Radius), false)
	limit := int(dist/testTank.Speed*TickRate) + 30 // + slack for the initial turn and slopes
	for i := 0; len(u.Orders) > 0 && i < limit; i++ {
		w.Step(nil)
		checkInvariants(t, w, u)
		if pl.Water[u.Cell] {
			t.Fatalf("land unit on water cell %d", u.Cell)
		}
	}
	if len(u.Orders) > 0 {
		t.Fatalf("did not arrive within %d ticks (%.1f units left)", limit, u.Pos.Norm().AngleTo(target)*pl.Radius)
	}
	if d := u.Pos.Norm().AngleTo(target) * u.Pos.Len(); d > 2 {
		t.Fatalf("arrived %v units from target", d)
	}
}

// Antipodal targets (exact and near): no NaN, and the unit still arrives.
func TestAntipodalTarget(t *testing.T) {
	for _, name := range []string{"exact", "near"} {
		t.Run(name, func(t *testing.T) {
			w := New(DefaultConfig())
			pl := allLand(w) // only geometry matters
			clearUnits(w)    // a slow commander (PA speed 8) in the path would only step aside slowly
			start := mathx.V3(0.3, 0.8, 0.5).Norm()
			target := start.Neg()
			if name == "near" {
				target = target.Add(mathx.V3(0, 0, 1e-7)).Norm()
			}
			u := w.SpawnUnit(testTank, 1, 1, start)
			move(w, u, target, false)
			limit := int(math.Pi*pl.Radius*1.1/testTank.Speed*TickRate) + 30
			for i := 0; len(u.Orders) > 0 && i < limit; i++ {
				w.Step(nil)
				checkInvariants(t, w, u)
			}
			if len(u.Orders) > 0 {
				t.Fatalf("did not arrive within %d ticks: %.1f left, orders %+v", limit, u.Pos.Norm().AngleTo(target)*u.Pos.Len(), u.Orders)
			}
			if d := u.Pos.Norm().AngleTo(target) * u.Pos.Len(); d > 2 {
				t.Fatalf("arrived %v units from target", d)
			}
		})
	}
}

// Turning is rate-limited: an order directly behind the unit never flips its heading in one tick.
func TestSmoothTurning(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	u := w.SpawnUnit(testTank, 1, 1, mathx.V3(0, 0, 1))
	behind, _ := advance(mathx.V3(0, 0, 1), u.Forward.Neg(), 0.2)
	move(w, u, behind, false)
	prev := u.Forward
	// Turn per tick plus the step's own rotation of the tangent frame
	// (speed·dt/radius ≈ 0.002 rad).
	maxTurn := turnRate(u.Def)*TickDT + 0.005
	for i := 0; len(u.Orders) > 0 && i < 400; i++ {
		w.Step(nil)
		if turn := prev.AngleTo(u.Forward); turn > maxTurn {
			t.Fatalf("tick %d: heading turned %v rad, max %v", i, turn, maxTurn)
		}
		prev = u.Forward
	}
	if len(u.Orders) > 0 {
		t.Fatal("did not arrive")
	}
}

// Land units never enter water and naval units never enter land, even when
// ordered onto the other layer's terrain.
func TestPassabilityByLayer(t *testing.T) {
	w := New(DefaultConfig())
	pl := w.Bodies[0].Terrain
	cmd := w.Unit(w.Players[0].Commander)
	start := cmd.Pos.Norm()
	clearUnits(w) // test units spawn where the commander stood

	// A land unit ordered to the antipode of its commander (opposite continent or sea).
	tank := w.SpawnUnit(testTank, 1, 1, start)
	// A boat in the sea cell farthest from land... any water cell with water neighbors.
	var sea mathx.Vec3
	for i, c := range pl.Cells {
		if !pl.Water[i] {
			continue
		}
		all := true
		for _, n := range pl.Neighbors[i] {
			all = all && pl.Water[n]
		}
		if all {
			sea = c
			break
		}
	}
	boat := w.SpawnUnit(testBoat, 1, 1, sea)

	w.Step([]protocol.Command{
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{tank.ID}, Body: 1, Pos: start.Neg()},
		{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{boat.ID}, Body: 1, Pos: start},
	})
	for i := 0; i < 3000 && (len(tank.Orders) > 0 || len(boat.Orders) > 0); i++ {
		w.Step(nil)
		checkInvariants(t, w, tank)
		checkInvariants(t, w, boat)
		if pl.Water[tank.Cell] {
			t.Fatalf("tick %d: land unit entered water cell %d", i, tank.Cell)
		}
		if !pl.Water[boat.Cell] {
			t.Fatalf("tick %d: naval unit entered land cell %d", i, boat.Cell)
		}
	}
	if len(tank.Orders) > 0 || len(boat.Orders) > 0 {
		t.Fatal("units should finish (or give up) their orders")
	}
}

func TestAirIgnoresTerrain(t *testing.T) {
	w := New(DefaultConfig())
	pl := w.Bodies[0].Terrain
	start := w.Unit(w.Players[0].Commander).Pos.Norm()
	w.removeUnit(w.Players[1].Commander) // it sits near the antipode and would shoot the plane down
	plane := w.SpawnUnit(testPlane, 1, 1, start)
	target := start.Neg()
	move(w, plane, target, false)
	sawWater := false
	for i := 0; len(plane.Orders) > 0 && i < 2000; i++ {
		w.Step(nil)
		checkInvariants(t, w, plane)
		sawWater = sawWater || pl.Water[plane.Cell]
	}
	if len(plane.Orders) > 0 {
		t.Fatal("plane did not arrive")
	}
	if !sawWater {
		t.Log("note: flight path never crossed water on this seed")
	}
}

// Queued (Append) orders run in sequence; Stop clears them.
func TestQueuedMovesAndStop(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	u := w.SpawnUnit(testTank, 1, 1, mathx.V3(0, 0, 1))
	a, _ := advance(mathx.V3(0, 0, 1), u.Forward, 0.05)
	b, _ := advance(a, u.Forward, 0.05)
	move(w, u, a, false)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: b, Append: true}})
	if len(u.Orders) != 2 {
		t.Fatalf("%d orders, want 2", len(u.Orders))
	}
	for i := 0; len(u.Orders) > 0 && i < 400; i++ {
		w.Step(nil)
	}
	if d := u.Pos.Norm().AngleTo(b) * u.Pos.Len(); d > 2 {
		t.Fatalf("ended %v from the second waypoint", d)
	}
	move(w, u, a, false)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdStop, Units: []protocol.EntityID{u.ID}}})
	p := u.Pos
	for range 20 {
		w.Step(nil)
	}
	if u.Pos != p || len(u.Orders) != 0 {
		t.Fatal("unit kept moving after Stop")
	}
}

// 50 moving units give the same hash across two runs.
func TestMovementDeterminism(t *testing.T) {
	run := func() uint64 {
		w := New(DefaultConfig())
		rng := w.Rand()
		pl := w.Bodies[0].Terrain
		var cmds []protocol.Command
		for i := 0; i < 50; i++ {
			def := []*defs.Def{testTank, testBoat, testPlane}[i%3]
			u := w.SpawnUnit(def, 1, 1, pl.Cells[rng.IntN(len(pl.Cells))])
			cmds = append(cmds, protocol.Command{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID},
				Body: 1, Pos: pl.Cells[rng.IntN(len(pl.Cells))]})
		}
		w.Step(cmds)
		for range 600 {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hash differs: %x vs %x", a, b)
	}
}
