package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// spawnOn is spawn on any body.
func spawnOn(t testing.TB, w *World, id protocol.DefID, owner protocol.PlayerID, body protocol.BodyID, dir mathx.Vec3) *Unit {
	t.Helper()
	u := w.SpawnUnit(defs.Get(id), owner, body, dir)
	if u == nil {
		t.Fatalf("spawn %s failed", id)
	}
	return u
}

// gateWorld is a world of dry land with a moon, and player 1's linked pair of
// teleporters: one at the returned point of body 1, one on the moon.
func gateWorld(t testing.TB) (w *World, base, moon mathx.Vec3, a, b *Unit) {
	t.Helper()
	w = New(moonConfig(1))
	allLand(w)
	base, moon = mathx.V3(0.3, 0.8, 0.5).Norm(), mathx.V3(0.2, 0.7, -0.4).Norm()
	for _, u := range w.Units {
		u.Def = tough(u.Def)
		u.Health = u.Def.MaxHealth
	}
	a, b = spawn(t, w, defs.Teleporter, 1, base), spawnOn(t, w, defs.Teleporter, 1, MoonID, moon)
	link(w, a, b)
	return w, base, moon, a, b
}

// tough is d with health for anything.
func tough(d *defs.Def) *defs.Def {
	c := *d
	c.MaxHealth = 1e9
	return &c
}

func link(w *World, a, b *Unit) {
	w.Step([]protocol.Command{{Player: a.Owner, Kind: protocol.CmdLink, Units: []protocol.EntityID{a.ID}, Target: b.ID}})
}

func give(w *World, u *Unit, c protocol.Command) {
	c.Player, c.Units = u.Owner, []protocol.EntityID{u.ID}
	w.Step([]protocol.Command{c})
}

// CmdLink pairs own teleporters, one link each, and takes links away again.
func TestTeleporterLinks(t *testing.T) {
	w, base, _, a, b := gateWorld(t)
	links := func(x, y *Unit) bool { return x.gate.link == y.ID && y.gate.link == x.ID }
	if !links(a, b) {
		t.Fatal("not linked")
	}
	c := spawn(t, w, defs.Teleporter, 1, at(w, base, 100, 0))
	enemy := spawn(t, w, defs.Teleporter, 2, at(w, base, 0, 100))
	plant := spawn(t, w, defs.EnergyPlant, 1, at(w, base, 0, -100))
	link(w, a, enemy)
	link(w, a, plant)
	if !links(a, b) {
		t.Fatal("linked to something else")
	}
	link(w, a, c)
	if !links(a, c) || b.gate.link != 0 {
		t.Fatal("the new link did not replace the old one")
	}
	link(w, a, a)
	if a.gate.link != 0 || c.gate.link != 0 {
		t.Fatal("still linked to itself or to the old one")
	}
	link(w, a, b)
	b.Health = 0
	w.Step(nil)
	if a.gate.link != 0 {
		t.Fatal("linked to a teleporter that is gone")
	}
}

// A pair uses its energy only while it is linked and finished, and works only
// while there is enough of it.
func TestTeleporterEnergy(t *testing.T) {
	w, _, _, a, b := gateWorld(t)
	w.Step(nil)
	use := float64(2 * a.Def.EnergyUse)
	if got := w.Players[0].Energy.Demand; got != use {
		t.Fatalf("a pair uses %v energy, want %v", got, use)
	}
	if !a.gate.open || !b.gate.open {
		t.Fatal("not open")
	}
	b.Built = 0.5
	w.Step(nil)
	w.Step(nil)
	if a.gate.open || w.Players[0].Energy.Demand != 0 {
		t.Fatal("open, or using energy, with one end unfinished")
	}
	b.Built = 1
	spawn(t, w, defs.Radar, 1, at(w, a.Pos.Norm(), 0, 200)) // 2150 a second against the commander's 2000
	w.Players[0].Energy.Stored = 0
	w.Step(nil)
	w.Step(nil)
	if a.gate.open {
		t.Fatal("open without enough energy")
	}
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, a.Pos.Norm(), 40, 0))
	give(w, tank, protocol.Command{Kind: protocol.CmdTeleport, Target: a.ID})
	for range 10 * TickRate {
		w.Step(nil)
	}
	if tank.Body != 1 || surfaceDist(w.Body(1), tank.Pos, a.Pos) < a.Def.Radius {
		t.Fatalf("body %d, %v from the closed teleporter", tank.Body, surfaceDist(w.Body(1), tank.Pos, a.Pos))
	}
	w.Players[0].Energy.Stored = 40000
	if !stepUntil(w, 5*TickRate, func() bool { return tank.Body == MoonID }) {
		t.Fatal("did not go through once there was energy")
	}
}

// A unit sent through walks clear of the other end; only land units go.
func TestTeleportWalksThrough(t *testing.T) {
	w, base, _, a, b := gateWorld(t)
	for _, id := range []protocol.DefID{defs.BotRaider, defs.VehicleTank, defs.Commander, defs.VehicleFlame, defs.VehicleTitan} {
		u := spawn(t, w, id, 1, at(w, base, 70, 0))
		give(w, u, protocol.Command{Kind: protocol.CmdTeleport, Target: a.ID})
		if !stepUntil(w, 20*TickRate, func() bool { return u.Body == MoonID }) {
			t.Fatalf("%s did not go through: %+v", id, u.Orders)
		}
		if !stepUntil(w, 30*TickRate, func() bool { return len(u.Orders) == 0 }) {
			t.Fatalf("%s is still busy: %+v", id, u.Orders)
		}
		if d := surfaceDist(w.Body(MoonID), u.Pos, b.Pos); d < b.Def.Radius+u.Def.Radius {
			t.Errorf("%s stands %v from the middle of the other end", id, d)
		}
		if u.Cell != w.Body(MoonID).Terrain.CellAt(u.Pos) {
			t.Errorf("%s has the wrong cell", id)
		}
		give(w, u, protocol.Command{Kind: protocol.CmdTeleport, Target: b.ID})
		if !stepUntil(w, 20*TickRate, func() bool { return u.Body == 1 }) {
			t.Fatalf("%s did not come back", id)
		}
		w.removeUnit(u.ID)
	}
	for _, id := range []protocol.DefID{defs.AirFighter, defs.OrbitalFighter} {
		u := spawn(t, w, id, 1, at(w, base, 70, 0))
		give(w, u, protocol.Command{Kind: protocol.CmdTeleport, Target: a.ID})
		if len(u.Orders) != 0 {
			t.Errorf("%s took the order", id)
		}
	}
	enemy := spawn(t, w, defs.VehicleTank, 2, at(w, base, 0, 150))
	give(w, enemy, protocol.Command{Kind: protocol.CmdTeleport, Target: a.ID})
	if len(enemy.Orders) != 0 {
		t.Error("an enemy may use it")
	}
}

// An order on another body goes through the teleporters by itself, also at the
// end of a queue, and through two pairs when it takes two.
func TestOrdersCrossBodies(t *testing.T) {
	cfg := moonConfig(1)
	cfg.Bodies = 3
	w := New(cfg)
	allLand(w)
	base, moon := mathx.V3(0.3, 0.8, 0.5).Norm(), mathx.V3(0.2, 0.7, -0.4).Norm()
	tank := spawn(t, w, defs.VehicleTank, 1, base)
	goal := mathx.V3(-0.5, 0.6, 0.1).Norm()
	order := protocol.Command{Kind: protocol.CmdAttackMove, Body: MoonID, Pos: goal}
	give(w, tank, order)
	if len(tank.Orders) != 0 {
		t.Fatal("took an order there is no way to")
	}
	a, b := spawn(t, w, defs.Teleporter, 1, at(w, base, 60, 0)), spawnOn(t, w, defs.Teleporter, 1, MoonID, moon)
	c, d := spawnOn(t, w, defs.Teleporter, 1, MoonID, mathx.V3(0.4, 0.7, -0.4).Norm()), spawnOn(t, w, defs.Teleporter, 1, 3, moon)
	link(w, a, b)
	link(w, c, d)
	w.Players[0].Energy.Stored = 45000

	give(w, tank, order)
	if !stepUntil(w, 120*TickRate, func() bool { return tank.Body == MoonID && len(tank.Orders) == 0 }) || surfaceDist(w.Body(MoonID), tank.Pos, goal) > 5 {
		t.Fatalf("body %d, orders %+v", tank.Body, tank.Orders)
	}

	w.removeUnit(tank.ID)
	tank = spawn(t, w, defs.VehicleTank, 1, base)
	give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: at(w, base, -30, 0)})
	give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: 3, Pos: goal, Append: true})
	give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: 3, Pos: moon, Append: true})
	if n := len(tank.Orders); n != 5 { // here, two teleporters, there, there
		t.Fatalf("%d orders: %+v", n, tank.Orders)
	}
	if !stepUntil(w, 240*TickRate, func() bool {
		w.Players[0].Energy.Stored = 45000
		return tank.Body == 3 && len(tank.Orders) <= 1
	}) {
		t.Fatalf("body %d, orders %+v", tank.Body, tank.Orders)
	}

	// A fabricator builds on the other body; its site there counts, not the one
	// at the same coordinates here.
	fab := spawn(t, w, defs.VehicleFabricator, 1, base)
	give(w, fab, protocol.Command{Kind: protocol.CmdBuild, Body: MoonID, Pos: goal, Def: defs.EnergyPlant})
	built := func() (n int) {
		for _, u := range w.Units {
			if u.Def.ID == defs.EnergyPlant && u.Body == MoonID {
				n++
			}
		}
		return n
	}
	if !stepUntil(w, 120*TickRate, func() bool { return built() == 1 }) || fab.Body != MoonID {
		t.Fatalf("body %d, %d plants, orders %+v", fab.Body, built(), fab.Orders)
	}
}

// Losing the teleporter, or its link, takes away the orders for the other side
// and leaves the ones before it.
func TestTeleportOrdersEndWithTheGate(t *testing.T) {
	for _, kill := range []bool{true, false} {
		w, base, moon, a, b := gateWorld(t)
		tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 100, 0))
		give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: at(w, base, 100, 20)})
		give(w, tank, protocol.Command{Kind: protocol.CmdMove, Body: MoonID, Pos: moon, Append: true})
		if len(tank.Orders) != 3 {
			t.Fatalf("orders %+v", tank.Orders)
		}
		if kill {
			a.Health = 0
			w.Step(nil)
			if len(tank.Orders) != 1 {
				t.Fatalf("orders %+v", tank.Orders)
			}
		} else {
			link(w, b, b)
		}
		if !stepUntil(w, 30*TickRate, func() bool { return len(tank.Orders) == 0 }) || tank.Body != 1 {
			t.Fatalf("body %d, orders %+v", tank.Body, tank.Orders)
		}
	}
}

// An army goes through in reasonable time and stands clear of the other end.
func TestArmyTeleports(t *testing.T) {
	for _, c := range []struct {
		def     protocol.DefID
		n       int
		seconds int
	}{{defs.BotRaider, 100, 60}, {defs.VehicleTank, 60, 75}} {
		w, base, _, a, b := gateWorld(t)
		var ids []protocol.EntityID
		var us []*Unit
		for i := range c.n {
			u := spawn(t, w, c.def, 1, at(w, base, 60+float64(i%10)*13, float64(i/10)*13-60))
			ids, us = append(ids, u.ID), append(us, u)
		}
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdTeleport, Units: ids, Target: a.ID}})
		ticks := 0
		over := func() bool {
			ticks++
			for _, u := range us {
				if u.Body != MoonID {
					return false
				}
			}
			return true
		}
		if !stepUntil(w, c.seconds*TickRate, over) {
			n := 0
			for _, u := range us {
				if u.Body == MoonID {
					n++
				}
			}
			t.Fatalf("%d of %d %s through after %d s", n, c.n, c.def, c.seconds)
		}
		t.Logf("%d %s: %.1f s", c.n, c.def, float64(ticks)/TickRate)
		for range 20 * TickRate {
			w.Step(nil)
		}
		for _, u := range us {
			if d := surfaceDist(w.Body(MoonID), u.Pos, b.Pos); d < b.Def.Radius {
				t.Errorf("one stands in the teleporter, %v from its middle", d)
				break
			}
		}
	}
}

func TestTeleportDeterminism(t *testing.T) {
	run := func() uint64 {
		w, base, moon, _, _ := gateWorld(t)
		var ids []protocol.EntityID
		for i := range 30 {
			ids = append(ids, spawn(t, w, defs.VehicleTank, 1, at(w, base, 60+float64(i%6)*13, float64(i/6)*13)).ID)
		}
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids, Body: MoonID, Pos: at(w, moon, 80, 0)}})
		for range 30 * TickRate {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("hashes %x and %x", a, b)
	}
}

// The snapshot shows an own teleporter's link and whether it is open, and of an
// enemy's only whether it is open.
func TestTeleporterSnapshot(t *testing.T) {
	w, base, _, a, b := gateWorld(t)
	spawn(t, w, defs.BotRaider, 2, at(w, base, 40, 0))
	w.updateVision()
	find := func(s protocol.Snapshot) protocol.UnitState {
		for _, u := range s.Units {
			if u.ID == a.ID {
				return u
			}
		}
		t.Fatal("not in the snapshot")
		return protocol.UnitState{}
	}
	if u := find(w.SnapshotFor(1)); u.Link != b.ID || !u.Open {
		t.Errorf("own: link %d, open %v", u.Link, u.Open)
	}
	if u := find(w.SnapshotFor(2)); u.Link != 0 || !u.Open {
		t.Errorf("enemy's: link %d, open %v", u.Link, u.Open)
	}
}

// A titan gets in past a building next to the teleporter, from every side, and
// two streams of them pass each other.
func TestTitansGetIn(t *testing.T) {
	through := func(w *World, us []*Unit, body protocol.BodyID) func() bool {
		return func() bool {
			w.Players[0].Energy.Stored = 45000
			for _, u := range us {
				if u.Body != body {
					return false
				}
			}
			return true
		}
	}
	for i := range 5 {
		w, base, _, a, _ := gateWorld(t)
		spawn(t, w, defs.VehicleFactory, 1, at(w, base, 0, 31))
		x, y := mathx.Cos(float64(i)*1.256), mathx.Sin(float64(i)*1.256)
		u := spawn(t, w, defs.VehicleTitan, 1, at(w, base, 110*x, 110*y))
		give(w, u, protocol.Command{Kind: protocol.CmdTeleport, Target: a.ID})
		if !stepUntil(w, 60*TickRate, through(w, []*Unit{u}, MoonID)) {
			t.Errorf("from side %d: stuck %v from the middle", i, surfaceDist(w.Body(1), u.Pos, a.Pos))
		}
	}
	w, base, moon, a, b := gateWorld(t)
	var here, there []*Unit
	for i := range 4 {
		u, v := spawn(t, w, defs.VehicleTitan, 1, at(w, base, 80+float64(i)*50, 0)), spawnOn(t, w, defs.VehicleTitan, 1, MoonID, at(w, moon, 40+float64(i)*25, 0))
		give(w, u, protocol.Command{Kind: protocol.CmdTeleport, Target: a.ID})
		give(w, v, protocol.Command{Kind: protocol.CmdTeleport, Target: b.ID})
		here, there = append(here, u), append(there, v)
	}
	ok1, ok2 := through(w, here, MoonID), through(w, there, 1)
	if !stepUntil(w, 150*TickRate, func() bool { a, b := ok1(), ok2(); return a && b }) {
		t.Error("two-way traffic is stuck")
	}
}

// Orders queued behind a teleporter are for the other side: they are taken with
// targets there, and end if the unit never gets there.
func TestQueuedOrdersStayOnTheirBody(t *testing.T) {
	w, base, moon, a, b := gateWorld(t)
	fab := spawn(t, w, defs.VehicleFabricator, 1, at(w, base, 60, 0))
	here := spawn(t, w, defs.EnergyPlant, 1, at(w, base, 0, 90))
	there := spawnOn(t, w, defs.EnergyPlant, 1, MoonID, at(w, moon, 0, 60))
	here.Built, there.Built = 0.5, 0.5
	give(w, fab, protocol.Command{Kind: protocol.CmdTeleport, Target: a.ID})
	give(w, fab, protocol.Command{Kind: protocol.CmdMove, Body: MoonID, Pos: at(w, moon, 0, 50), Append: true})
	give(w, fab, protocol.Command{Kind: protocol.CmdAssist, Target: there.ID, Append: true})
	give(w, fab, protocol.Command{Kind: protocol.CmdAssist, Target: here.ID, Append: true}) // and back again
	if !stepUntil(w, 120*TickRate, func() bool {
		w.Players[0].Energy.Stored = 45000
		if fab.Body == MoonID && here.Built > 0.5 {
			t.Fatal("builds on the other body")
		}
		return there.Built >= 1 && here.Built >= 1
	}) {
		t.Fatalf("built %v and %v, orders %+v", there.Built, here.Built, fab.Orders)
	}

	// The link goes to another place while the unit is on its way.
	c := spawn(t, w, defs.Teleporter, 1, at(w, base, -150, 0))
	give(w, fab, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: at(w, base, 100, 0)})
	give(w, fab, protocol.Command{Kind: protocol.CmdBuild, Body: MoonID, Def: defs.EnergyPlant, Pos: at(w, moon, 40, 80), Append: true})
	link(w, a, c)
	n := len(w.Units)
	for range 90 * TickRate {
		w.Players[0].Energy.Stored = 45000
		w.Step(nil)
	}
	if len(w.Units) != n || fab.Body != 1 || len(fab.Orders) != 0 {
		t.Fatalf("%d units, want %d; body %d, orders %+v", len(w.Units), n, fab.Body, fab.Orders)
	}
	_ = b
}

// A commander's Uber Cannon and missiles go on reloading on the other side, and a hidden
// enemy's body stays a secret.
func TestTeleportDetails(t *testing.T) {
	w, base, moon, a, _ := gateWorld(t)
	c := spawn(t, w, defs.Commander, 1, at(w, base, 30, 0))
	give(w, c, protocol.Command{Kind: protocol.CmdTeleport, Target: a.ID})
	c.combat.special, c.combat.second.cooldown = 1000, 1000
	if !stepUntil(w, 20*TickRate, func() bool { return c.Body == MoonID }) || c.combat.special < 500 || c.combat.second.cooldown < 500 {
		t.Fatalf("body %d, special weapon ready in %d, second in %d", c.Body, c.combat.special, c.combat.second.cooldown)
	}
	w.removeUnit(c.ID)
	hidden := spawnOn(t, w, defs.VehicleTank, 2, MoonID, moon.Neg())
	tank := spawn(t, w, defs.VehicleTank, 1, at(w, base, 100, 0))
	w.updateVision()
	w.applyCommands([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{tank.ID}, Target: hidden.ID}})
	for _, o := range tank.Orders {
		if o.Kind == OrderTeleport {
			t.Fatal("the way to a hidden enemy gives its body away")
		}
	}
}
