package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func patrol(w *World, owner protocol.PlayerID, ids []protocol.EntityID, center mathx.Vec3, radius float64) {
	w.Step([]protocol.Command{{Player: owner, Kind: protocol.CmdPatrol, Units: ids, Body: 1,
		Pos: center.Scale(w.Bodies[0].Radius), Radius: radius}})
}

func patrolDist(w *World, a, b mathx.Vec3) float64 {
	return float64(a.Norm().AngleTo(b.Norm()) * w.Bodies[0].Radius)
}

// Patrolling units wander all over the circle and never leave it.
func TestPatrolStaysInCircle(t *testing.T) {
	w, base := combatWorld()
	const radius = 60.0
	var units []*Unit
	var ids []protocol.EntityID
	for _, d := range []protocol.DefID{defs.BotRaider, defs.BotRaider, defs.VehicleTank, defs.AirFighter} {
		u := spawn(t, w, d, 1, at(w, base, float64(5*len(units)), 0))
		units, ids = append(units, u), append(ids, u.ID)
	}
	patrol(w, 1, ids, base, radius)
	far := make([]float64, len(units))
	for range 60 * TickRate {
		w.Step(nil)
		for i, u := range units {
			if len(u.Orders) == 0 || u.Orders[len(u.Orders)-1].Kind != OrderPatrol {
				t.Fatalf("%s lost its patrol order: %+v", u.Def.ID, u.Orders)
			}
			d := patrolDist(w, base, u.Pos)
			// Arrival slack and crowd separation can push a unit a little past
			// a waypoint on the rim.
			if d > radius+2*u.Def.Radius+2 {
				t.Fatalf("tick %d: %s is %.1f from the center (radius %.0f)", w.tick, u.Def.ID, d, radius)
			}
			far[i] = max(far[i], d)
		}
	}
	for i, u := range units {
		if far[i] < radius/2 {
			t.Errorf("%s never got further than %.1f from the center: not wandering", u.Def.ID, far[i])
		}
		if leg := u.Orders[len(u.Orders)-1].Leg; leg < 3 {
			t.Errorf("%s picked only %d waypoints in 60 s", u.Def.ID, leg)
		}
	}
}

// A patrolling unit engages an enemy that enters the circle, then goes on
// patrolling.
func TestPatrolEngagesEnemy(t *testing.T) {
	w, base := combatWorld()
	guard := spawn(t, w, defs.BotRaider, 1, base)
	patrol(w, 1, []protocol.EntityID{guard.ID}, base, 80)
	stepUntil(w, 3*TickRate, func() bool { return false })
	intruder := spawn(t, w, defs.BotFabricator, 2, at(w, base, -50, 30))
	if !stepUntil(w, 30*TickRate, gone(w, intruder)) {
		t.Fatalf("the patrol never killed the intruder (guard at %.1f from it, orders %+v)",
			guard.Pos.Sub(intruder.Pos).Len(), guard.Orders)
	}
	if w.Unit(guard.ID) == nil || guard.Orders[len(guard.Orders)-1].Kind != OrderPatrol {
		t.Fatalf("guard should still be patrolling: %+v", guard.Orders)
	}
}

// Same seed and commands give the same game; the waypoints come from a hash,
// not the world RNG.
func TestPatrolDeterministic(t *testing.T) {
	run := func() (uint64, mathx.Vec3) {
		w, base := combatWorld()
		var ids []protocol.EntityID
		for i := range 6 {
			ids = append(ids, spawn(t, w, defs.BotRaider, 1, at(w, base, float64(6*i), 0)).ID)
		}
		patrol(w, 1, ids, base, 70)
		rng, _ := w.pcg.MarshalBinary()
		stepUntil(w, 40*TickRate, func() bool { return false })
		rng2, _ := w.pcg.MarshalBinary()
		if string(rng) != string(rng2) {
			t.Error("patrol drew from the world RNG")
		}
		return w.Hash(), w.Unit(ids[0]).Pos
	}
	h1, p1 := run()
	h2, p2 := run()
	if h1 != h2 || p1 != p2 {
		t.Fatalf("two runs differ: %x %v vs %x %v", h1, p1, h2, p2)
	}
	a := patrolPoint(1, 7, 3, mathx.V3(0, 1, 0), 50, 500)
	if b := patrolPoint(1, 7, 3, mathx.V3(0, 1, 0), 50, 500); a != b {
		t.Fatal("patrolPoint is not pure")
	}
	if b := patrolPoint(1, 8, 3, mathx.V3(0, 1, 0), 50, 500); a == b {
		t.Fatal("two units got the same waypoint")
	}
}

// The patrol order shows in the snapshot with its radius; the inserted legs
// do not.
func TestPatrolSnapshot(t *testing.T) {
	w, base := combatWorld()
	u := spawn(t, w, defs.BotRaider, 1, base)
	patrol(w, 1, []protocol.EntityID{u.ID}, base, 40)
	stepUntil(w, TickRate, func() bool { return len(u.Orders) == 2 })
	if len(u.Orders) != 2 || !u.Orders[0].patrolLeg() {
		t.Fatalf("expected a leg in front of the patrol: %+v", u.Orders)
	}
	var st protocol.UnitState
	for _, s := range w.Snapshot().Units {
		if s.ID == u.ID {
			st = s
		}
	}
	if len(st.OrderQueue) != 1 || st.OrderQueue[0].Kind != protocol.OrderPatrol || st.OrderQueue[0].Radius != 40 {
		t.Fatalf("order queue %+v, want one patrol of radius 40", st.OrderQueue)
	}
	// Invalid patrols are ignored.
	patrol(w, 1, []protocol.EntityID{u.ID}, base, 0)
	if u.Orders[len(u.Orders)-1].Radius != 40 {
		t.Fatal("a zero-radius patrol replaced the order")
	}
}

// A factory given a patrol becomes a patrol rally point: its new units patrol.
func TestPatrolRallyPoint(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	spot := nearDir(w, f.Pos.Norm(), 120)
	w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdPatrol, Units: []protocol.EntityID{f.ID},
		Body: f.Body, Pos: spot.Scale(w.Bodies[0].Radius), Radius: 50}})
	if f.RallyRadius != 50 || f.Rally == (mathx.Vec3{}) {
		t.Fatalf("rally %v radius %v", f.Rally, f.RallyRadius)
	}
	queue(w, f, defs.BotRaider, 1, false)
	var made *Unit
	if !stepUntil(w, 60*TickRate, func() bool {
		for _, u := range w.Units {
			if u.ID > f.ID && u.Def.ID == defs.BotRaider {
				made = u
			}
		}
		return made != nil
	}) {
		t.Fatal("no raider produced")
	}
	if len(made.Orders) == 0 || made.Orders[len(made.Orders)-1].Kind != OrderPatrol || made.Orders[len(made.Orders)-1].Radius != 50 {
		t.Fatalf("new unit orders %+v, want a patrol", made.Orders)
	}
	stepUntil(w, 40*TickRate, func() bool { return false })
	if d := patrolDist(w, spot, made.Pos); d > 50+2*made.Def.Radius+2 {
		t.Errorf("rally patroller is %.1f from the circle center", d)
	}
	setRally(w, f, f.Rally)
	if f.RallyRadius != 0 {
		t.Error("a plain rally point should clear the patrol")
	}
}

// G14 + T2: a land unit's patrol waypoints never land on a cliff cell (cliffs
// are impassable for land), even when the circle straddles a cliff edge, and
// the unit never stands on one while patrolling.
func TestPatrolAvoidsCliffs(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Seed, cfg.Cliffs = 1, true
	w := New(cfg)
	b := w.Bodies[0]
	pl := b.Terrain
	cmdr := w.Unit(w.Players[0].Commander)
	// Center the circle on a walkable cell next to a cliff, reachable from
	// the commander, closest to it.
	center, best := int32(-1), 10.0
	for i, cl := range pl.Cliff {
		if !cl {
			continue
		}
		for _, n := range pl.Neighbors[i] {
			if !pl.Walkable(n) || !b.Nav.Reachable(protocol.LayerLand, cmdr.Cell, n) {
				continue
			}
			if a := pl.Cells[n].AngleTo(pl.Cells[cmdr.Cell]); a < best {
				center, best = n, a
			}
		}
	}
	if center < 0 {
		t.Fatal("no walkable cell next to a cliff")
	}
	const radius = 40.0
	cliffsInCircle := 0
	for i, cl := range pl.Cliff {
		if cl && patrolDist(w, pl.Cells[center], pl.Cells[i]) < radius {
			cliffsInCircle++
		}
	}
	if cliffsInCircle == 0 {
		t.Fatal("test circle contains no cliff cells")
	}
	p := &Order{Kind: OrderPatrol, Body: b.ID, Pos: pl.Cells[center].Scale(b.Radius), Radius: radius}
	for range 300 {
		pt := w.patrolWaypoint(cmdr, b, p)
		if c := pl.CellAt(pt.Norm()); pl.Cliff[c] {
			t.Fatalf("leg %d: waypoint on cliff cell %d", p.Leg, c)
		}
	}
	// Walk the commander there and let it patrol.
	patrol(w, 1, []protocol.EntityID{cmdr.ID}, pl.Cells[center], radius)
	for range 90 * TickRate {
		w.Step(nil)
		if pl.Cliff[cmdr.Cell] {
			t.Fatalf("tick %d: commander on cliff cell %d", w.tick, cmdr.Cell)
		}
	}
	if leg := cmdr.Orders[len(cmdr.Orders)-1].Leg; leg < 3 {
		t.Errorf("commander picked only %d waypoints", leg)
	}
}
