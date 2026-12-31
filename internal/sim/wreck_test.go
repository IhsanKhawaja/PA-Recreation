package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func kill(w *World, u *Unit, over float64) {
	u.Health = -over
	w.Step(nil)
}

func reclaim(w *World, u *Unit, target protocol.EntityID, pos mathx.Vec3, radius float64) {
	w.Step([]protocol.Command{{Player: u.Owner, Kind: protocol.CmdReclaim, Units: []protocol.EntityID{u.ID}, Target: target, Body: 1, Pos: pos, Radius: radius}})
}

// wreckWorld has a fabricator of player 1 with energy, no income and room for metal.
func wreckWorld(t *testing.T) (*World, *Unit, mathx.Vec3) {
	w, base := flatWorld()
	fab := spawn(t, w, defs.BotFabricator, 1, base)
	spawn(t, w, defs.EnergyPlant, 1, at(w, base, -60, 0))
	spawn(t, w, defs.MetalStorage, 1, at(w, base, -60, 40))
	see(w)
	w.Players[0].Metal.Stored = 0
	return w, fab, base
}

// What a wreck holds: half the cost, less with overkill or half built, and
// nothing after a delete or for what died in orbit.
func TestWreckMetal(t *testing.T) {
	w, base := flatWorld()
	tank := defs.Get(defs.VehicleTank)
	for i, c := range []struct {
		def         protocol.DefID
		built, over float64
		want        float64
	}{
		{defs.VehicleTank, 1, 0, tank.Cost.Metal / 2},
		{defs.VehicleTank, 1, tank.MaxHealth / 2, tank.Cost.Metal / 4},
		{defs.VehicleTank, 1, 2 * tank.MaxHealth, 0},
		{defs.BotFactory, 0.5, 0, 150},
		{defs.AirFighter, 1, 0, defs.Get(defs.AirFighter).Cost.Metal / 2},
		{defs.OrbitalFighter, 1, 0, 0},
	} {
		u := spawn(t, w, c.def, 1, at(w, base, float64(40*i), 0))
		u.Built = c.built
		kill(w, u, c.over)
		k := w.Wreck(u.ID)
		if c.want == 0 {
			if k != nil {
				t.Errorf("case %d: a wreck with %v metal, want none", i, k.Metal)
			}
			continue
		}
		if k == nil || math.Abs(k.Metal-c.want) > 1e-9 {
			t.Errorf("case %d: %+v, want %v metal", i, k, c.want)
		} else if h := k.Pos.Len(); math.Abs(h-505) > 0.01 {
			t.Errorf("case %d: the wreck floats at %v", i, h)
		}
	}
	plant := spawn(t, w, defs.EnergyPlant, 1, at(w, base, 0, 80))
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdDeleteStructures, Units: []protocol.EntityID{plant.ID}}})
	if w.Unit(plant.ID) != nil || w.Wreck(plant.ID) != nil {
		t.Error("a deleted structure should leave nothing")
	}
}

// Reclaiming one wreck: the metal arrives at the build rate, costs energy, and
// adds up to what the wreck held. Then the wreck is gone and so is the order.
func TestReclaimOne(t *testing.T) {
	w, fab, base := wreckWorld(t)
	dead := spawn(t, w, defs.VehicleTank, 2, at(w, base, 100, 0))
	kill(w, dead, 0)
	metal := w.Wreck(dead.ID).Metal
	reclaim(w, fab, dead.ID, mathx.Vec3{}, 0)
	if !stepUntil(w, 20*TickRate, func() bool { return w.Wreck(dead.ID).Metal < metal }) {
		t.Fatal("it never got to work")
	}
	if fab.reclaiming != dead.ID || w.SnapshotFor(1).Units[0].Reclaiming != dead.ID {
		t.Error("the snapshot doesn't say what it reclaims")
	}
	w.Step(nil)
	if got := w.Players[0].Metal.Income; math.Abs(got-fab.Def.BuildRate) > 1e-9 {
		t.Errorf("metal income %v while reclaiming, want the build rate %v", got, fab.Def.BuildRate)
	}
	if got, want := w.Players[0].Energy.Demand, float64(fab.Def.BuildRate*fab.Def.EnergyPerMetal); got != want {
		t.Errorf("energy demand %v, want %v", got, want)
	}
	if !stepUntil(w, 60*TickRate, func() bool { return len(fab.Orders) == 0 }) {
		t.Fatalf("not done: %+v", fab.Orders)
	}
	w.Step(nil)
	if got := w.Players[0].Metal.Stored; math.Abs(got-metal) > 0.1 {
		t.Errorf("got %v metal out of a wreck of %v", got, metal)
	}
	if !stepUntil(w, TickRate, func() bool { return len(w.SnapshotFor(1).Wrecks) == 0 }) { // when it next looks there
		t.Error("the wreck is left in the snapshot")
	}
}

// A circle: everything in it goes, nearest first, and nothing outside it.
func TestReclaimCircle(t *testing.T) {
	w, fab, base := wreckWorld(t)
	var in []protocol.EntityID
	for i := range 5 {
		u := spawn(t, w, defs.BotRaider, 2, at(w, base, 80+float64(8*i), float64(20*(i%2))))
		in = append(in, u.ID)
		kill(w, u, 0)
	}
	out := spawn(t, w, defs.BotRaider, 2, at(w, base, 80, 90))
	kill(w, out, 0)
	reclaim(w, fab, 0, at(w, base, 96, 10).Scale(505), 45)
	if !stepUntil(w, 120*TickRate, func() bool { return len(fab.Orders) == 0 }) {
		t.Fatalf("not done: %+v", fab.Orders)
	}
	for i, id := range in {
		if w.Wreck(id) != nil {
			t.Errorf("wreck %d is still there", i)
		}
	}
	if w.Wreck(out.ID) == nil {
		t.Error("it went outside the circle")
	}
}

// Full storage: the builder waits by the wreck instead of wasting it.
func TestReclaimWaitsWhenStorageIsFull(t *testing.T) {
	w, fab, base := wreckWorld(t)
	dead := spawn(t, w, defs.VehicleTank, 2, at(w, base, 30, 0))
	kill(w, dead, 0)
	metal := w.Wreck(dead.ID).Metal
	w.Players[0].Metal.Stored = w.Players[0].Metal.Capacity
	reclaim(w, fab, dead.ID, mathx.Vec3{}, 0)
	for range 2 * TickRate {
		w.Step(nil)
	}
	if k := w.Wreck(dead.ID); k == nil || k.Metal != metal || len(fab.Orders) != 1 {
		t.Fatalf("wreck %+v, orders %+v; want both untouched", k, fab.Orders)
	}
	w.Players[0].Metal.Stored = 0
	if !stepUntil(w, 60*TickRate, func() bool { return w.Wreck(dead.ID) == nil }) {
		t.Error("it didn't go on once there was room")
	}
}

// A team knows a wreck as it last saw it: not one it never saw, and not that a
// remembered one is gone.
func TestWrecksInTheFog(t *testing.T) {
	w, fab, base := wreckWorld(t)
	far := spawn(t, w, defs.BotRaider, 2, at(w, base, -400, 0))
	kill(w, far, 0)
	scout := spawn(t, w, defs.AirFighter, 1, at(w, base, 300, 200))
	seen := spawn(t, w, defs.VehicleTank, 2, at(w, base, 300, 200))
	see(w)
	kill(w, seen, 0)
	see(w)
	w.removeUnit(scout.ID)
	see(w)
	list := func(p protocol.PlayerID) []protocol.WreckState { return w.SnapshotFor(p).Wrecks }
	if l := list(1); len(l) != 1 || l[0].ID != seen.ID {
		t.Fatalf("player 1 knows %+v, want the tank only", l)
	}
	if l := list(2); len(l) != 2 {
		t.Fatalf("player 2 knows %d wrecks, want its own 2", len(l))
	}
	reclaim(w, fab, far.ID, mathx.Vec3{}, 0)
	if len(fab.Orders) != 0 {
		t.Error("accepted an order on a wreck its team never saw")
	}
	w.takeMetal(seen.ID, 1e9, 1)
	see(w)
	if l := list(1); len(l) != 1 || l[0].Metal != defs.Get(defs.VehicleTank).Cost.Metal/2 {
		t.Errorf("player 1 learned about the fog: %+v", l)
	}
	if l := w.Snapshot().Wrecks; len(l) != 1 {
		t.Errorf("%d wrecks in the open view, want 1", len(l))
	}
	spawn(t, w, defs.AirFighter, 1, at(w, base, 300, 200))
	spawn(t, w, defs.AirFighter, 2, at(w, base, 300, 200))
	see(w)
	if l := list(1); len(l) != 0 || len(w.Wrecks) != 1 {
		t.Errorf("after a look: %+v, %d kept", l, len(w.Wrecks))
	}
}

// Snapshots share the wreck list, so one that was handed out never changes.
func TestWreckListIsNeverRewritten(t *testing.T) {
	w, fab, base := wreckWorld(t)
	dead := spawn(t, w, defs.VehicleTank, 2, at(w, base, 30, 0))
	kill(w, dead, 0)
	see(w)
	old := w.SnapshotFor(1).Wrecks
	if len(old) != 1 || &old[0] != &w.SnapshotFor(1).Wrecks[0] {
		t.Fatal("an unchanged list should be the same one")
	}
	metal := old[0].Metal
	reclaim(w, fab, dead.ID, mathx.Vec3{}, 0)
	for range 2 * TickRate {
		w.Step(nil)
	}
	if now := w.SnapshotFor(1).Wrecks; now[0].Metal >= metal || old[0].Metal != metal {
		t.Errorf("old list says %v (was %v), new one %v", old[0].Metal, metal, now[0].Metal)
	}
}

// Too many wrecks: the small ones go first.
func TestMaxWrecks(t *testing.T) {
	w, _ := flatWorld()
	d := defs.Get(defs.BotRaider)
	for i := range MaxWrecks + 1 {
		w.Wrecks = append(w.Wrecks, Wreck{ID: protocol.EntityID(1000 + i), Def: d, Body: 1, Metal: float64(1 + (i*7919)%MaxWrecks)})
	}
	w.sortWrecks()
	if n := len(w.Wrecks); n != MaxWrecks*9/10 {
		t.Fatalf("%d wrecks left", n)
	}
	for _, k := range w.Wrecks {
		if k.Metal < MaxWrecks/10 {
			t.Fatalf("kept one with %v metal", k.Metal)
		}
	}
}

// The same battle and reclaiming twice gives the same state.
func TestReclaimDeterministic(t *testing.T) {
	run := func() uint64 {
		w, fab, base := wreckWorld(t)
		for i := range 6 {
			spawn(t, w, defs.BotRaider, 1, at(w, base, 40, float64(8*i)))
			spawn(t, w, defs.BotRaider, 2, at(w, base, 100, float64(8*i)))
		}
		reclaim(w, fab, 0, at(w, base, 70, 0).Scale(505), 80)
		for i := range 30 * TickRate {
			if i%100 == 0 {
				reclaim(w, fab, 0, at(w, base, 70, 0).Scale(505), 80)
			}
			w.Step(nil)
		}
		if len(w.Wrecks) == 0 {
			t.Fatal("no wrecks")
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Errorf("hashes %x and %x", a, b)
	}
}

// A wreck that somebody else took out of sight: the order is as good as any,
// and the builder finds out by going there.
func TestReclaimGoneWreck(t *testing.T) {
	for _, circle := range []bool{false, true} {
		w, fab, base := wreckWorld(t)
		scout := spawn(t, w, defs.AirFighter, 1, at(w, base, 300, 0))
		dead := spawn(t, w, defs.VehicleTank, 2, at(w, base, 300, 0))
		see(w)
		kill(w, dead, 0)
		see(w)
		w.removeUnit(scout.ID)
		see(w)
		w.takeMetal(dead.ID, 1e9, 1)
		see(w)
		if n := len(w.SnapshotFor(1).Wrecks); n != 1 {
			t.Fatalf("setup: player 1 remembers %d wrecks, want 1", n)
		}
		if circle {
			reclaim(w, fab, 0, w.wreckAt(dead.ID).Pos, 40)
		} else {
			reclaim(w, fab, dead.ID, mathx.Vec3{}, 0)
		}
		if len(fab.Orders) == 0 {
			t.Fatal("the order gave away that the wreck is gone")
		}
		from := fab.Pos
		if !stepUntil(w, 90*TickRate, func() bool { return len(fab.Orders) == 0 }) || fab.Pos.Dist(from) < 80 {
			t.Errorf("circle %v: went %.0f, orders %+v; want a walk there and then nothing", circle, fab.Pos.Dist(from), fab.Orders)
		}
	}
}

// Nearly full storage: builders take what fits and no more, so that no metal
// is lost.
func TestReclaimWastesNothing(t *testing.T) {
	for _, stored := range []float64{1, 1.5} { // of the capacity; above it as with a big starting stockpile
		w, _, base := wreckWorld(t)
		for i := range 5 {
			fab := spawn(t, w, defs.BotFabricator, 1, at(w, base, float64(10*i), 20))
			_ = fab
		}
		dead := spawn(t, w, defs.VehicleTank, 2, at(w, base, 20, 5))
		dead.Def = defs.Get(defs.VehicleFactory)
		kill(w, dead, 0)
		m := &w.Players[0].Metal
		m.Stored = stored * m.Capacity
		m.Over = m.Stored - m.Capacity
		for _, u := range w.Units {
			if u.Def.ID == defs.BotFabricator {
				reclaim(w, u, dead.ID, mathx.Vec3{}, 0)
			}
		}
		had, k := m.Stored, w.wreckAt(dead.ID).Metal
		site := w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, 1, at(w, base, 0, -20))
		site.Built = 0.01
		var fab *Unit
		for _, u := range w.Units {
			if u.Def.ID == defs.BotFabricator {
				fab = u
			}
		}
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAssist, Units: []protocol.EntityID{fab.ID}, Target: site.ID}})
		start := site.Built
		for range 5 * TickRate {
			w.Step(nil)
		}
		used := (site.Built - start) * site.Def.Cost.Metal
		took := k - w.wreckAt(dead.ID).Metal
		if lost := had + took - used - m.Stored; used < 5 || lost > 1 {
			t.Errorf("stored %v of capacity: %.1f taken, %.1f used, %.1f lost", stored, took, used, lost)
		}
	}
}

// A commander on its way to an Uber Cannon target that dies goes straight on
// to the wreck that comes next.
func TestReclaimAfterDeadSpecialTarget(t *testing.T) {
	w, base := flatWorld()
	com := spawn(t, w, defs.Commander, 1, base)
	dead := spawn(t, w, defs.VehicleTank, 2, at(w, base, -90, 0))
	foe := spawn(t, w, defs.VehicleTank, 2, at(w, base, 165, 0))
	see(w)
	kill(w, dead, 0)
	w.Players[0].Metal.Stored = 0
	com.Orders = []Order{
		{Kind: OrderMove, Body: 1, Pos: foe.Pos, Group: 1, Approach: true},
		{Kind: OrderSpecial, Body: 1, Target: foe.ID},
		{Kind: OrderReclaim, Body: 1, Target: dead.ID, Pos: dead.Pos},
	}
	kill(w, foe, 0)
	w.Step(nil)
	if len(com.Orders) == 0 || com.Orders[0].Pos.Dist(dead.Pos) > 1 {
		t.Errorf("orders %+v, want the walk to the wreck at %v", com.Orders, dead.Pos)
	}
}
