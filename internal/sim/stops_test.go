package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// made has f build one of d and returns it as it comes out.
func made(t *testing.T, w *World, f *Unit, d protocol.DefID) *Unit {
	t.Helper()
	have := len(structuresOf(w, d))
	queue(w, f, d, 1, false)
	if !stepUntil(w, 90*TickRate, func() bool { return len(structuresOf(w, d)) > have }) {
		t.Fatalf("no %s", d)
	}
	all := structuresOf(w, d)
	return all[len(all)-1]
}

// What a factory was told, with Shift for more, is what its units do, in that order.
func TestFactoryPassesItsOrdersOn(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	near := func(d float64) mathx.Vec3 { return nearDir(w, f.Pos.Norm(), d).Scale(w.Bodies[0].Radius) }
	p, q, r := near(60), near(-60), near(120)
	give := func(c protocol.Command) {
		c.Player, c.Units, c.Body = f.Owner, []protocol.EntityID{f.ID}, f.Body
		w.Step([]protocol.Command{c})
	}
	give(protocol.Command{Kind: protocol.CmdSetRally, Pos: p})
	plain := w.Hash()
	give(protocol.Command{Kind: protocol.CmdSetRally, Pos: q, Count: 1, Append: true})
	if w.Hash() == plain {
		t.Error("the hash doesn't show the second order")
	}
	give(protocol.Command{Kind: protocol.CmdPatrol, Pos: r, Radius: 30, Append: true})
	if f.Rally != p || f.RallyRadius != 0 {
		t.Fatalf("the rally point is %v, %v", f.Rally, f.RallyRadius)
	}
	for _, u := range w.SnapshotFor(f.Owner).Units {
		if u.ID == f.ID && (len(u.Stops) != 3 || u.Stops[0].Kind != protocol.OrderMove || u.Stops[1].Kind != protocol.OrderAttackMove || u.Stops[2].Radius != 30) {
			t.Fatalf("the player sees %+v", u.Stops)
		}
	}
	for _, u := range w.SnapshotFor(3 - f.Owner).Units {
		if u.ID == f.ID && u.Stops != nil {
			t.Fatal("the enemy sees where the factory's units go")
		}
	}
	u := made(t, w, f, defs.BotRaider)
	kinds := []OrderKind{OrderMove, OrderAttackMove, OrderPatrol}
	if len(u.Orders) != len(kinds) {
		t.Fatalf("the unit got %+v", u.Orders)
	}
	for i, k := range kinds {
		if u.Orders[i].Kind != k {
			t.Fatalf("order %d is %+v", i, u.Orders[i])
		}
	}
	// Without Shift a new one takes the place of them all, and a zero one ends them.
	give(protocol.Command{Kind: protocol.CmdSetRally, Pos: q, Count: 1})
	if u = made(t, w, f, defs.BotRaider); len(u.Orders) != 1 || u.Orders[0].Kind != OrderAttackMove || u.Orders[0].Pos.Dist(q) > 40 { // the first one may have the place itself
		t.Fatalf("then %+v", u.Orders)
	}
	give(protocol.Command{Kind: protocol.CmdSetRally})
	if f.Rally != (mathx.Vec3{}) || f.stops != nil {
		t.Fatalf("still %v %+v", f.Rally, f.stops)
	}
}

// New units stay with somebody: a builder helps a factory, a tank follows the
// commander. When he is gone they are told nothing.
func TestFactoryUnitsStayWithSomebody(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	f := factoryFor(t, w, defs.BotFactory)
	c := commander(w, int(f.Owner)-1)
	other := w.SpawnUnit(defs.Get(defs.BotFactory), f.Owner, f.Body, nearDir(w, f.Pos.Norm(), 70))
	stay := func(id protocol.EntityID) {
		w.Step([]protocol.Command{{Player: f.Owner, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{f.ID}, Target: id}})
	}
	stay(f.ID)
	if len(f.stops) != 0 {
		t.Fatal("a factory can't send its units to itself")
	}
	stay(other.ID)
	if u := made(t, w, f, defs.BotFabricator); len(u.Orders) == 0 || u.Orders[len(u.Orders)-1].Kind != OrderAssist {
		t.Fatalf("the builder got %+v", u.Orders)
	}
	if u := made(t, w, f, defs.BotRaider); len(u.Orders) == 0 || u.Orders[0].Kind != OrderMove {
		t.Fatalf("the raider got %+v", u.Orders)
	}
	stay(c.ID)
	if u := made(t, w, f, defs.BotRaider); len(u.Orders) == 0 || u.Orders[len(u.Orders)-1].Kind != OrderFollow {
		t.Fatalf("the raider got %+v", u.Orders)
	}
	tank := w.SpawnUnit(defs.Get(defs.VehicleTank), f.Owner, f.Body, nearDir(w, f.Pos.Norm(), 90))
	stay(tank.ID)
	w.removeUnit(tank.ID)
	made(t, w, f, defs.BotRaider)
	if len(f.stops) != 0 || f.Rally != (mathx.Vec3{}) {
		t.Fatalf("it still thinks of the lost tank: %+v", f.stops)
	}
}

// Patrols in a row are a route: round and round, in order.
func TestPatrolRoute(t *testing.T) {
	w, base := combatWorld()
	u := spawn(t, w, defs.BotRaider, 1, at(w, base, 0, 0))
	stops := []mathx.Vec3{at(w, base, 90, 0), at(w, base, 90, 90), at(w, base, 0, 90)}
	for i, p := range stops {
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdPatrol, Units: []protocol.EntityID{u.ID}, Body: 1, Pos: p, Radius: 12, Append: i > 0}})
		for range 7 { // it is on its way when the next one comes
			w.Step(nil)
		}
	}
	var seen []int
	for range 120 * TickRate {
		w.Step(nil)
		for i, p := range stops {
			if patrolDist(w, p, u.Pos) < 16 && (len(seen) == 0 || seen[len(seen)-1] != i) {
				seen = append(seen, i)
			}
		}
		if u.route() < 2 && u.Orders[0].Kind == OrderPatrol {
			t.Fatalf("the route is lost: %+v", u.Orders)
		}
	}
	if len(seen) < 6 {
		t.Fatalf("it came by %v", seen)
	}
	for i, s := range seen {
		if s != i%3 {
			t.Fatalf("it came by %v", seen)
		}
	}
}

// A patrol can be of the whole planet, and then goes everywhere on it.
func TestPatrolOfThePlanet(t *testing.T) {
	const r = 500.0
	up := mathx.V3(0, 1, 0)
	var half [2]int
	for leg := range uint32(400) {
		p := patrolPoint(1, 7, leg, up, PatrolMaxRadiusFactor*r, r)
		if p.Y > 0 {
			half[0]++
		} else {
			half[1]++
		}
	}
	if half[0] < 160 || half[1] < 160 {
		t.Errorf("%d waypoints on the near half, %d on the far one", half[0], half[1])
	}
	if got := clampPatrolRadius(&Body{Radius: r}, 1e9); got < 3*r {
		t.Errorf("a patrol reaches %v", got)
	}
}
