package sim

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// pathOrder is one unit with a move order and where it must end up.
type pathOrder struct {
	u      *Unit
	target mathx.Vec3 // ordered point (unit direction)
	end    mathx.Vec3 // where it should stop: target if reachable, else the closest reachable cell
	ticks  int        // generous time limit

	done   bool       // order finished (set by runOrders)
	stopAt mathx.Vec3 // position when it finished; idle units may be shoved later by passers-by
}

// straightOn reports whether the great circle from a to b stays on water
// (water = true) or on land (water = false).
func straightOn(w *World, a, b mathx.Vec3, water bool) bool {
	pl := w.Bodies[0].Terrain
	n := int(a.AngleTo(b)/0.002) + 1
	for k := 0; k <= n; k++ {
		if pl.WaterAt(a.Slerp(b, float64(k)/float64(n))) != water {
			return false
		}
	}
	return true
}

// isolation is the minimum surface distance between any two order
// endpoints (or existing units) in makeOrders.
const isolation = 40.0

// crowdedSpot reports whether start a or target c is within isolation of an
// existing unit or of another order's target.
func crowdedSpot(w *World, orders []pathOrder, a, c mathx.Vec3) bool {
	r := w.Bodies[0].Terrain.Radius
	near := func(p, q mathx.Vec3) bool { return p.AngleTo(q)*r < isolation }
	for _, u := range w.Units {
		if near(u.Pos.Norm(), a) || near(u.Pos.Norm(), c) {
			return true
		}
	}
	for _, o := range orders {
		if near(o.target, c) || near(o.target, a) || near(o.end, c) {
			return true
		}
	}
	return false
}

// runOrders steps the world until every order finishes or its time limit
// passes, checking per-tick invariants and layer passability.
func runOrders(t *testing.T, w *World, orders []pathOrder) {
	t.Helper()
	record := func() {
		for i := range orders {
			if o := &orders[i]; !o.done && len(o.u.Orders) == 0 {
				o.done, o.stopAt = true, o.u.Pos
			}
		}
	}
	t.Helper()
	pl := w.Bodies[0].Terrain
	limit := 0
	for _, o := range orders {
		limit = max(limit, o.ticks)
	}
	for tick := 0; tick < limit; tick++ {
		busy := false
		for _, o := range orders {
			busy = busy || len(o.u.Orders) > 0
		}
		if !busy {
			break
		}
		w.Step(nil)
		record()
		for _, o := range orders {
			checkInvariants(t, w, o.u)
			if water := pl.Water[o.u.Cell]; water != (o.u.Layer == protocol.LayerNaval) {
				t.Fatalf("tick %d: %v unit %d on wrong terrain at cell %d", tick, o.u.Layer, o.u.ID, o.u.Cell)
			}
		}
	}
	for _, o := range orders {
		if len(o.u.Orders) > 0 {
			t.Errorf("%v unit %d did not finish within %d ticks", o.u.Layer, o.u.ID, o.ticks)
			continue
		}
		if d := o.stopAt.Norm().AngleTo(o.end) * o.stopAt.Len(); d > 2 {
			t.Errorf("%v unit %d stopped %.1f units from where it should (gave up?)", o.u.Layer, o.u.ID, d)
		}
	}
}

// makeOrders spawns n units of def on random cells of their layer and orders
// each to a random target whose straight route crosses the other terrain.
// With reachableOnly the target is in the same component. Starts and ends are
// kept apart from other units' starts and ends, so separation and crowded
// arrival do not interfere with what these tests measure (pathing).
func makeOrders(t *testing.T, w *World, def *defs.Def, n int, reachableOnly bool, rng *rand.Rand) []pathOrder {
	t.Helper()
	b := w.Bodies[0]
	pl := b.Terrain
	naval := def.Layer == protocol.LayerNaval
	var orders []pathOrder
	var cmds []protocol.Command
	for tries := 0; len(orders) < n && tries < 100000; tries++ {
		from, to := int32(rng.IntN(len(pl.Cells))), int32(rng.IntN(len(pl.Cells)))
		if pl.Water[from] != naval || pl.Water[to] != naval {
			continue
		}
		reach := b.Nav.Reachable(def.Layer, from, to)
		if reachableOnly != reach {
			continue
		}
		a, c := pl.Cells[from], pl.Cells[to]
		if reach && straightOn(w, a, c, naval) {
			continue // want a straight route blocked by the other terrain
		}
		if crowdedSpot(w, orders, a, c) {
			continue
		}
		p := b.Nav.FindPath(def.Layer, from, to)
		end := c
		if !p.Reached {
			end = a // already at the closest reachable cell
			if len(p.Waypoints) > 0 {
				end = pl.Cells[p.Waypoints[len(p.Waypoints)-1]]
			}
		}
		length := 0.0
		for k := 1; k < len(p.Cells); k++ {
			length += pl.Cells[p.Cells[k-1]].AngleTo(pl.Cells[p.Cells[k]]) * pl.Radius
		}
		u := w.SpawnUnit(def, 1, 1, a)
		orders = append(orders, pathOrder{u: u, target: c, end: end, ticks: int(length/def.Speed*TickRate*1.3) + 60})
		cmds = append(cmds, protocol.Command{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: c.Scale(pl.Radius)})
	}
	if len(orders) < n {
		t.Fatalf("test setup: only found %d/%d orders", len(orders), n)
	}
	w.Step(cmds)
	return orders
}

// Land units walk around water to targets whose straight route crosses it,
// arrive at the exact point, and plan exactly one path per order.
func TestLandUnitsPathAroundWater(t *testing.T) {
	for seed := uint64(1); seed <= 3; seed++ {
		cfg := DefaultConfig()
		cfg.Seed = seed
		w := New(cfg)
		clearUnits(w)
		orders := makeOrders(t, w, testTank, 15, true, rand.New(rand.NewPCG(seed, 11)))
		runOrders(t, w, orders)
		if w.pathRequests != uint64(len(orders)) {
			t.Errorf("seed %d: %d path requests for %d orders, want exactly one each", seed, w.pathRequests, len(orders))
		}
	}
}

// Naval units sail around land.
func TestNavalUnitsPathAroundLand(t *testing.T) {
	for seed := uint64(1); seed <= 3; seed++ {
		cfg := DefaultConfig()
		cfg.Seed = seed
		w := New(cfg)
		clearUnits(w)
		orders := makeOrders(t, w, testBoat, 15, true, rand.New(rand.NewPCG(seed, 12)))
		runOrders(t, w, orders)
	}
}

// Targets in another component (another continent, or the other layer's
// terrain) send the unit to the closest reachable cell.
func TestUnreachableTargetGoesToClosest(t *testing.T) {
	for seed := uint64(1); seed <= 3; seed++ {
		cfg := DefaultConfig()
		cfg.Seed = seed
		w := New(cfg)
		start := w.Unit(w.Players[0].Commander).Pos
		clearUnits(w)
		b := w.Bodies[0]
		pl := b.Terrain
		rng := rand.New(rand.NewPCG(seed, 13))
		var orders []pathOrder
		if b.Nav.NumComponents(protocol.LayerLand) > 1 {
			orders = append(orders, makeOrders(t, w, testTank, 5, false, rng)...)
		}

		// A land unit ordered into the sea.
		tank := w.SpawnUnit(testTank, 1, 1, start)
		var sea int32 = -1
		for i := range pl.Cells {
			if pl.Water[i] {
				sea = int32(i)
				break
			}
		}
		p := b.Nav.FindPath(protocol.LayerLand, tank.Cell, sea)
		if p.Reached {
			t.Fatal("water target reported reachable for a land unit")
		}
		move(w, tank, pl.Cells[sea], false)
		orders = append(orders, pathOrder{u: tank, target: pl.Cells[sea], end: pl.Cells[p.Waypoints[len(p.Waypoints)-1]], ticks: 4000})
		runOrders(t, w, orders)
	}
}

// Air never asks for a path.
func TestAirDoesNotPath(t *testing.T) {
	w := New(DefaultConfig())
	plane := w.SpawnUnit(testPlane, 1, 1, w.Unit(w.Players[0].Commander).Pos)
	move(w, plane, plane.Pos.Neg(), false)
	for i := 0; len(plane.Orders) > 0 && i < 2000; i++ {
		w.Step(nil)
	}
	if w.pathRequests != 0 {
		t.Fatalf("air unit made %d path requests", w.pathRequests)
	}
}

// A new order replaces the path; queued orders each plan their own path when they start.
func TestPathPerOrder(t *testing.T) {
	w := New(DefaultConfig())
	pl := w.Bodies[0].Terrain
	u := w.Unit(w.Players[0].Commander)
	start := u.Pos.Norm()
	var near mathx.Vec3
	for i, c := range pl.Cells {
		if !pl.Water[i] && start.AngleTo(c)*pl.Radius > 30 && start.AngleTo(c)*pl.Radius < 60 && straightLand(w, start, c) {
			near = c
			break
		}
	}
	move(w, u, near, false)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: start, Append: true}})
	for i := 0; len(u.Orders) > 0 && i < 1000; i++ {
		w.Step(nil)
	}
	if len(u.Orders) > 0 {
		t.Fatal("orders did not finish")
	}
	if w.pathRequests != 2 {
		t.Fatalf("%d path requests for 2 orders", w.pathRequests)
	}
	if d := u.Pos.Norm().AngleTo(start) * u.Pos.Len(); d > 2 {
		t.Fatalf("ended %.1f from the queued target", d)
	}
	if math.IsNaN(u.Pos.X) {
		t.Fatal("NaN")
	}
}
