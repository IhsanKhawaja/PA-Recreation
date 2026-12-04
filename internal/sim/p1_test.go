package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Tests for the P1 protocol batch: order queues in the snapshot (V2/V3),
// CmdFollow (G5) and CmdDeleteStructures (G9).

func snapUnit(t *testing.T, s protocol.Snapshot, id protocol.EntityID) protocol.UnitState {
	t.Helper()
	for _, u := range s.Units {
		if u.ID == id {
			return u
		}
	}
	t.Fatalf("unit %d not in snapshot", id)
	return protocol.UnitState{}
}

func follow(w *World, u *Unit, target protocol.EntityID, appendIt bool) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdFollow, Units: []protocol.EntityID{u.ID}, Target: target, Append: appendIt}})
}

func deleteStructures(w *World, player protocol.PlayerID, ids ...protocol.EntityID) {
	w.Step([]protocol.Command{{Player: player, Kind: protocol.CmdDeleteStructures, Units: ids}})
}

func TestSnapshotOrderQueueMoves(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	tank := w.SpawnUnit(defs.Get(defs.VehicleTank), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 30))
	other := w.SpawnUnit(defs.Get(defs.VehicleTank), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), -30))
	var pts []mathx.Vec3
	for i := range 4 {
		p := nearDir(w, tank.Pos.Norm(), float64(60*(i+1))).Scale(w.Bodies[0].Radius)
		pts = append(pts, p)
		move(w, tank, p, i > 0)
	}
	move(w, other, pts[0], false)

	s := w.Snapshot()
	us := snapUnit(t, s, tank.ID)
	if len(us.OrderQueue) != 4 || us.Orders != 4 {
		t.Fatalf("want 4 queued orders, got %d (Orders %d): %+v", len(us.OrderQueue), us.Orders, us.OrderQueue)
	}
	for i, o := range us.OrderQueue {
		if o.Kind != protocol.OrderMove || o.Pos != pts[i] || o.Body != tank.Body || o.Target != 0 {
			t.Errorf("order %d = %+v, want move to %v", i, o, pts[i])
		}
	}
	if q := snapUnit(t, s, c.ID).OrderQueue; q != nil {
		t.Errorf("idle commander has order queue %+v", q)
	}
	// Queues share one backing array; appending to one must not clobber the next.
	before := snapUnit(t, s, other.ID).OrderQueue[0]
	_ = append(us.OrderQueue, protocol.OrderState{Kind: protocol.OrderAttack})
	if got := snapUnit(t, s, other.ID).OrderQueue[0]; got != before {
		t.Errorf("appending to one queue changed another: %+v -> %+v", before, got)
	}
	// The snapshot shares no memory with the World.
	us.OrderQueue[0].Pos = mathx.Vec3{}
	if tank.Orders[0].Pos != pts[0] {
		t.Error("editing the snapshot changed the unit's orders")
	}

	// A reached waypoint leaves the queue.
	if !stepUntil(w, 60*TickRate, func() bool { return len(tank.Orders) == 3 }) {
		t.Fatalf("first waypoint not reached")
	}
	if q := snapUnit(t, w.Snapshot(), tank.ID).OrderQueue; len(q) != 3 || q[0].Pos != pts[1] {
		t.Errorf("after the first waypoint: %+v", q)
	}
}

func TestSnapshotOrderQueueBuilds(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	b := w.Bodies[0]
	siteA := nearDir(w, c.Pos.Norm(), 25)
	siteB := nearDir(w, c.Pos.Norm(), -25)
	far := nearDir(w, c.Pos.Norm(), 200)
	build(w, c, defs.EnergyPlant, siteA, false)
	build(w, c, defs.EnergyPlant, siteB, true)
	build(w, c, defs.EnergyPlant, far, true)

	q := snapUnit(t, w.Snapshot(), c.ID).OrderQueue
	if len(q) != 3 {
		t.Fatalf("want 3 build orders, got %+v", q)
	}
	for i, o := range q {
		if o.Kind != protocol.OrderBuild || o.Def != defs.EnergyPlant {
			t.Errorf("order %d = %+v, want an energy plant build", i, o)
		}
		up := o.Pos.Norm()
		if math.Abs(o.Facing.Len()-1) > 1e-9 || math.Abs(o.Facing.Dot(up)) > 1e-9 {
			t.Errorf("order %d facing %v is not a unit tangent at %v", i, o.Facing, o.Pos)
		}
		if h := b.Terrain.HeightAt(up); math.Abs(o.Pos.Len()-h) > 1e-6 {
			t.Errorf("order %d at radius %v, want the ground %v", i, o.Pos.Len(), h)
		}
	}
	// The first build is placed: it points at the construction site.
	sites := structuresOf(w, defs.EnergyPlant)
	if len(sites) != 1 || q[0].Target != sites[0].ID || q[0].Pos != sites[0].Pos || q[0].Facing != sites[0].Forward {
		t.Errorf("current build %+v does not match its site %+v", q[0], sites)
	}
	if q[1].Target != 0 || !q[1].Pos.Norm().ApproxEq(siteB, 1e-9) || !q[2].Pos.Norm().ApproxEq(far, 1e-9) {
		t.Errorf("queued builds at the wrong place: %+v", q[1:])
	}
	// A later site is far away: once the commander gets to it, the approach
	// move the sim inserts is not shown as an order of its own.
	if !stepUntil(w, 60*TickRate, func() bool { return len(c.Orders) > 0 && c.Orders[0].Kind == OrderMove }) {
		t.Fatalf("no approach move: %+v", c.Orders)
	}
	s := snapUnit(t, w.Snapshot(), c.ID)
	if len(s.OrderQueue) != 1 || s.OrderQueue[0].Kind != protocol.OrderBuild || s.Orders != 2 {
		t.Errorf("approach leg shown: Orders %d, queue %+v", s.Orders, s.OrderQueue)
	}
	// The placed structure faces what the hologram showed.
	if !stepUntil(w, 60*TickRate, func() bool { return len(structuresOf(w, defs.EnergyPlant)) == 3 }) {
		t.Fatalf("far plant never placed")
	}
	if p := structuresOf(w, defs.EnergyPlant)[2]; !p.Forward.ApproxEq(q[2].Facing, 1e-9) {
		t.Errorf("placed facing %v, hologram facing %v", p.Forward, q[2].Facing)
	}
}

func TestFollowKeepsNearMovingTarget(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	leader := w.SpawnUnit(defs.Get(defs.VehicleTank), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 40))
	var fs []*Unit
	for i := range 3 {
		fs = append(fs, w.SpawnUnit(defs.Get(defs.VehicleTank), c.Owner, c.Body, nearDir(w, leader.Pos.Norm(), float64(-20*(i+1)))))
	}
	for _, f := range fs {
		follow(w, f, leader.ID, false)
		if l := len(f.Orders); l == 0 || f.Orders[l-1].Kind != OrderFollow || f.Orders[l-1].Target != leader.ID {
			t.Fatalf("follow not accepted: %+v", f.Orders)
		}
	}
	q := snapUnit(t, w.Snapshot(), fs[0].ID).OrderQueue
	if len(q) != 1 || q[0].Kind != protocol.OrderFollow || q[0].Target != leader.ID || q[0].Pos != leader.Pos {
		t.Errorf("follow order in snapshot: %+v", q)
	}

	dest := nearDir(w, leader.Pos.Norm(), 250)
	move(w, leader, dest, false)
	if !stepUntil(w, 60*TickRate, func() bool { return len(leader.Orders) == 0 }) {
		t.Fatalf("leader did not arrive")
	}
	for range 10 * TickRate {
		w.Step(nil)
	}
	b := w.Bodies[0]
	for i, f := range fs {
		if d := surfaceDist(b, f.Pos, leader.Pos); d > float64(FollowSlack*followDist(f, leader))+10 {
			t.Errorf("follower %d is %.1f from the stopped leader", i, d)
		}
		if len(f.Orders) == 0 || f.Orders[len(f.Orders)-1].Kind != OrderFollow {
			t.Errorf("follower %d lost its follow order: %+v", i, f.Orders)
		}
		if q := snapUnit(t, w.Snapshot(), f.ID).OrderQueue; len(q) != 1 || q[0].Kind != protocol.OrderFollow {
			t.Errorf("follower %d chase leg shown in snapshot: %+v", i, q)
		}
	}

	// The leader dies: followers drop the order and stop where they are.
	leader.Health = 0
	w.Step(nil)
	w.Step(nil)
	for i, f := range fs {
		if len(f.Orders) != 0 {
			t.Errorf("follower %d still has orders after the target died: %+v", i, f.Orders)
		}
	}
}

func TestFollowRejectedAndQueued(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c, enemy := commander(w, 0), commander(w, 1)
	tank := w.SpawnUnit(defs.Get(defs.VehicleTank), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 30))
	follow(w, tank, enemy.ID, false)
	follow(w, tank, tank.ID, false)
	follow(w, tank, 9999, false)
	if len(tank.Orders) != 0 {
		t.Fatalf("invalid follows accepted: %+v", tank.Orders)
	}
	plant := w.SpawnUnit(defs.Get(defs.EnergyPlant), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), -40))
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdFollow, Units: []protocol.EntityID{plant.ID}, Target: c.ID}})
	if len(plant.Orders) != 0 {
		t.Errorf("a structure accepted a follow order")
	}
	// Shift-queue: move first, then follow.
	move(w, tank, nearDir(w, tank.Pos.Norm(), 80).Scale(w.Bodies[0].Radius), false)
	follow(w, tank, c.ID, true)
	if len(tank.Orders) != 2 || tank.Orders[0].Kind != OrderMove || tank.Orders[1].Kind != OrderFollow {
		t.Errorf("queued follow: %+v", tank.Orders)
	}
}

func TestDeleteStructures(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c, enemy := commander(w, 0), commander(w, 1)
	plant := w.SpawnUnit(defs.Get(defs.EnergyPlant), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), -40))
	foe := w.SpawnUnit(defs.Get(defs.EnergyPlant), enemy.Owner, enemy.Body, nearDir(w, enemy.Pos.Norm(), 40))
	tank := w.SpawnUnit(defs.Get(defs.VehicleTank), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 60))
	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 25), false)
	sites := structuresOf(w, defs.EnergyPlant)
	var site *Unit
	for _, s := range sites {
		if s.Built < 1 {
			site = s
		}
	}
	if site == nil {
		t.Fatalf("no construction site among %v", sites)
	}
	w.Step(nil)
	income := w.Players[0].Energy.Income

	deleteStructures(w, c.Owner, plant.ID, site.ID, foe.ID, tank.ID, c.ID)
	for _, gone := range []protocol.EntityID{plant.ID, site.ID} {
		if w.Unit(gone) != nil {
			t.Errorf("structure %d not deleted", gone)
		}
	}
	for _, kept := range []*Unit{foe, tank, c} {
		if w.Unit(kept.ID) == nil {
			t.Errorf("%s %d deleted (only own structures may be)", kept.Def.ID, kept.ID)
		}
	}
	if len(c.Orders) != 0 {
		t.Errorf("commander kept its build order on the deleted site: %+v", c.Orders)
	}
	if w.Players[1].Kills != 0 {
		t.Errorf("deleting credited a kill")
	}
	w.Step(nil)
	if got, want := w.Players[0].Energy.Income, income-plant.Def.Production.Energy; got != want {
		t.Errorf("energy income %v after deleting a plant, want %v", got, want)
	}
	if over, _, _ := w.GameOver(); over {
		t.Errorf("deleting structures ended the game")
	}
}

// Deleting an unfinished factory with a queue cancels the site and its queue:
// nothing is spent on it afterwards and nothing comes out of it (G9, for G3).
func TestDeleteUnfinishedFactoryWithQueue(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	build(w, c, defs.BotFactory, nearDir(w, c.Pos.Norm(), 30), false)
	var site *Unit
	if !stepUntil(w, 60*TickRate, func() bool {
		if s := structuresOf(w, defs.BotFactory); len(s) > 0 && s[0].Built > 0 {
			site = s[0]
			return true
		}
		return false
	}) {
		t.Fatal("factory site never started")
	}
	queue(w, site, defs.BotRaider, 3, false)
	if site.Built >= 1 || len(site.Queue) != 3 {
		t.Fatalf("want an unfinished site with 3 queued, got built %v queue %v", site.Built, site.Queue)
	}
	if w.Players[0].Metal.Demand <= 0 {
		t.Fatalf("building the site spends no metal")
	}
	units := len(w.Units)

	deleteStructures(w, c.Owner, site.ID)
	if w.Unit(site.ID) != nil {
		t.Fatal("unfinished factory not deleted")
	}
	metal, energy := w.Players[0].Metal.Stored, w.Players[0].Energy.Stored
	for range 30 * TickRate {
		w.Step(nil)
	}
	p := w.Players[0]
	if p.Metal.Demand != 0 || p.Energy.Demand != 0 {
		t.Errorf("demand after deleting the site: metal %v energy %v, want 0", p.Metal.Demand, p.Energy.Demand)
	}
	if p.Metal.Stored < metal || p.Energy.Stored < energy {
		t.Errorf("stores fell after the delete: metal %v -> %v, energy %v -> %v", metal, p.Metal.Stored, energy, p.Energy.Stored)
	}
	if len(w.Units) != units-1 {
		t.Errorf("%d entities after the delete, want %d (did the queue produce something?)", len(w.Units), units-1)
	}
	for _, u := range w.Units {
		if u.Def.ID == defs.BotRaider {
			t.Errorf("raider %d produced by a deleted factory", u.ID)
		}
	}
	if len(c.Orders) != 0 {
		t.Errorf("commander kept an order on the deleted site: %+v", c.Orders)
	}
}

func TestSnapshotBuildingWalkThenSite(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 200), false)
	if len(structuresOf(w, defs.EnergyPlant)) != 0 {
		t.Fatalf("far site placed before the commander got there")
	}
	var site *Unit
	walked := 0
	ok := stepUntil(w, 60*TickRate, func() bool {
		if s := structuresOf(w, defs.EnergyPlant); len(s) > 0 {
			site = s[0]
		}
		b := snapUnit(t, w.Snapshot(), c.ID).Building
		if site == nil {
			walked++
			if b != 0 {
				t.Fatalf("walking builder reads Building %d", b)
			}
			return false
		}
		return b == site.ID
	})
	if !ok || walked < 10 {
		t.Fatalf("Building never read the site (walked %d ticks, site %v)", walked, site)
	}
	// Throttled progress (empty metal store, 0 < efficiency < 1) still counts.
	w.Players[0].Metal.Stored = 0
	w.Step(nil)
	if eff := w.Players[0].Eff.MetalEff; eff <= 0 || eff >= 1 {
		t.Fatalf("metal efficiency %v, want throttled", eff)
	}
	if b := snapUnit(t, w.Snapshot(), c.ID).Building; b != site.ID {
		t.Errorf("throttled builder reads Building %d, want %d", b, site.ID)
	}
	// Stop: no progress, no beam.
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdStop, Units: []protocol.EntityID{c.ID}}})
	if b := snapUnit(t, w.Snapshot(), c.ID).Building; b != 0 {
		t.Errorf("stopped builder reads Building %d", b)
	}
}

func TestSnapshotBuildingAssistAndFactory(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	fab := w.SpawnUnit(defs.Get(defs.BotFabricator), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), -30))
	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 20), false)
	site := structuresOf(w, defs.EnergyPlant)[0]
	assist(w, fab, site.ID, false)
	if !stepUntil(w, 20*TickRate, func() bool {
		s := w.Snapshot()
		return snapUnit(t, s, fab.ID).Building == site.ID && snapUnit(t, s, c.ID).Building == site.ID
	}) {
		t.Fatalf("commander and assisting fabricator never both read the shared site")
	}

	f := factoryFor(t, w, defs.BotFactory)
	w.Step(nil)
	if b := snapUnit(t, w.Snapshot(), f.ID).Building; b != 0 {
		t.Errorf("idle factory reads Building %d", b)
	}
	queue(w, f, defs.BotRaider, 1, false)
	w.Step(nil)
	if b := snapUnit(t, w.Snapshot(), f.ID).Building; b != f.ID {
		t.Errorf("producing factory reads Building %d, want its own ID %d", b, f.ID)
	}
	// A builder assisting the factory reads the factory.
	assist(w, fab, f.ID, false)
	if !stepUntil(w, 20*TickRate, func() bool { return snapUnit(t, w.Snapshot(), fab.ID).Building == f.ID }) {
		t.Errorf("fabricator assisting the factory never read it")
	}
	if !stepUntil(w, 120*TickRate, func() bool { return len(f.Queue) == 0 }) {
		t.Fatalf("raider never finished")
	}
	w.Step(nil)
	if b := snapUnit(t, w.Snapshot(), f.ID).Building; b != 0 {
		t.Errorf("factory with an empty queue reads Building %d", b)
	}
}

func TestSnapshotEfficiency(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	for _, p := range w.Snapshot().Players {
		if p.Metal.Efficiency != 1 || p.Energy.Efficiency != 1 {
			t.Errorf("player %d efficiency before the first tick = %v/%v, want 1", p.ID, p.Metal.Efficiency, p.Energy.Efficiency)
		}
	}
	c := commander(w, 0)
	build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 25), false)
	// Empty the metal store: the build now runs on income alone.
	w.Players[0].Metal.Stored = 0
	w.Step(nil)
	p := w.Snapshot().Players[0]
	want := w.Players[0].Eff.MetalEff
	if p.Metal.Efficiency != want || want <= 0 || want >= 1 {
		t.Errorf("metal efficiency %v, want the sim's factor %v in (0, 1)", p.Metal.Efficiency, want)
	}
	if p.Energy.Efficiency != 1 {
		t.Errorf("energy efficiency %v, want 1 (full store)", p.Energy.Efficiency)
	}
}

func TestP1Determinism(t *testing.T) {
	run := func() uint64 {
		w := New(DefaultConfig())
		allLand(w)
		c := commander(w, 0)
		leader := w.SpawnUnit(defs.Get(defs.VehicleTank), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), 40))
		f := w.SpawnUnit(defs.Get(defs.BotRaider), c.Owner, c.Body, nearDir(w, c.Pos.Norm(), -40))
		follow(w, f, leader.ID, false)
		move(w, leader, nearDir(w, leader.Pos.Norm(), 200), false)
		build(w, c, defs.EnergyPlant, nearDir(w, c.Pos.Norm(), 25), false)
		for range 100 {
			w.Step(nil)
		}
		deleteStructures(w, c.Owner, structuresOf(w, defs.EnergyPlant)[0].ID)
		for range 200 {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hash differs between identical runs: %x vs %x", a, b)
	}
}
