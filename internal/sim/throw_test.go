package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func countOf(w *World, id protocol.DefID, owner protocol.PlayerID, body protocol.BodyID) (n int) {
	for _, u := range w.Units {
		if u.Def.ID == id && u.Owner == owner && u.Body == body && u.Built >= 1 {
			n++
		}
	}
	return n
}

// The unit cannon holds what it makes, stops when it is full, and throws it to
// its rally point on its own planet or another.
func TestUnitCannon(t *testing.T) {
	w, base, moon := transportWorld(t)
	c := spawn(t, w, defs.UnitCannon, 1, base)
	fill := func(n int) {
		for range n {
			if !w.spawnFromFactory(c, defs.Get(defs.BotRaider)) {
				t.Fatal("no room")
			}
		}
	}
	fill(c.Def.Holds)
	if w.spawnFromFactory(c, defs.Get(defs.BotRaider)) {
		t.Error("it holds more than it can")
	}
	if s := w.SnapshotFor(1); s.Units[len(s.Units)-1].Held != c.Def.Holds {
		t.Errorf("shows %d aboard", s.Units[len(s.Units)-1].Held)
	}
	to := at(w, base, -400, 300)
	give(w, c, protocol.Command{Kind: protocol.CmdSetRally, Body: 1, Pos: to})
	if !stepUntil(w, 30*TickRate, func() bool { return countOf(w, defs.BotRaider, 1, 1) == c.Def.Holds }) {
		t.Fatalf("%d landed, %d left, %d in the air", countOf(w, defs.BotRaider, 1, 1), len(c.stock), len(w.Projectiles))
	}
	for _, u := range w.Units {
		if u.Def.ID == defs.BotRaider && surfaceDist(w.Body(1), u.Pos, to) > throwSpread+15 {
			t.Errorf("one landed %.0f away", surfaceDist(w.Body(1), u.Pos, to))
		}
	}
	give(w, c, protocol.Command{Kind: protocol.CmdSetRally, Body: MoonID, Pos: moon})
	fill(5)
	if !stepUntil(w, 90*TickRate, func() bool { return countOf(w, defs.BotRaider, 1, MoonID) == 5 }) {
		t.Fatalf("%d on the moon, %d in the air", countOf(w, defs.BotRaider, 1, MoonID), len(w.Projectiles))
	}
	give(w, c, protocol.Command{Kind: protocol.CmdSetRally, Body: 1})
	fill(1)
	for range 2 * TickRate {
		w.Step(nil)
	}
	if len(c.stock) != 1 {
		t.Error("it throws without a rally point")
	}
}

// It builds like any factory, and what it throws at the sea doesn't drown.
func TestUnitCannonBuilds(t *testing.T) {
	w, _, base := repairWorld(t)
	c := spawn(t, w, defs.UnitCannon, 1, at(w, base, 0, 120))
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{c.ID}, Body: 1, Pos: at(w, base, 200, 0)},
		{Player: 1, Kind: protocol.CmdQueueUnit, Units: []protocol.EntityID{c.ID}, Def: defs.BotRaider, Count: 3}})
	w.Player(1).Metal.Stored, w.Player(1).Energy.Stored = 4000, 60000
	if !stepUntil(w, 40*TickRate, func() bool { return countOf(w, defs.BotRaider, 1, 1) == 3 }) {
		t.Errorf("%d came out, queue %v", countOf(w, defs.BotRaider, 1, 1), c.Queue)
	}
}

// The Slinger throws Scrappers among the enemy for 50 metal each.
func TestSlinger(t *testing.T) {
	w, _, base := repairWorld(t)
	spawn(t, w, defs.Lob, 1, at(w, base, 0, 100))
	plant := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 0, 380))
	spawn(t, w, defs.AirScout, 1, at(w, base, 60, 380))
	p := w.Player(1)
	w.Step(nil)
	p.Metal.Stored = 1000
	seen := 0
	for range 25 * TickRate {
		w.Step(nil)
		seen = max(seen, countOf(w, defs.BotRaider, 1, 1))
	}
	if seen != 9 {
		t.Errorf("%d Scrappers, want 9 before it reloads", seen)
	}
	if plant.Health > 0 {
		t.Errorf("the plant has %.0f left", plant.Health)
	}
}

// A mine is seen by nobody but its owner and units that look for mines, in
// nobody's way, and goes off under the first enemy.
func TestMine(t *testing.T) {
	w, base := combatWorld()
	mine := spawn(t, w, defs.Mine, 1, base)
	near := spawn(t, w, defs.DefenseTurret, 2, at(w, base, 50, 0))
	spawn(t, w, defs.AdvRadar, 2, at(w, base, 90, 40))
	for range 5 * TickRate {
		w.Step(nil)
	}
	if mine.Health <= 0 || w.unitVisibleTo(2, mine) {
		t.Fatal("a turret finds the mine")
	}
	for _, b := range w.SnapshotFor(2).Blips {
		if b.Pos.Sub(mine.Pos).Len() < 5 {
			t.Error("radar finds the mine")
		}
	}
	own := spawn(t, w, defs.VehicleTank, 1, at(w, base, -40, 0))
	near.Health = 0
	give(w, own, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: at(w, base, 40, 0)})
	for range 10 * TickRate {
		w.Step(nil)
	}
	if mine.Health <= 0 || own.Health < own.Def.MaxHealth {
		t.Fatal("its owner sets it off")
	}
	own.Health = 0
	foe := spawn(t, w, defs.VehicleTank, 2, at(w, base, 60, 0))
	give(w, foe, protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: at(w, base, -60, 0)})
	for range 15 * TickRate {
		w.Step(nil)
	}
	if mine.Health > 0 || foe.Health > 0 {
		t.Errorf("the mine has %.0f, the tank %.0f", mine.Health, foe.Health)
	}
	// A Skimmer sees them from afar, and the tank beside it shoots them.
	second := spawn(t, w, defs.Mine, 1, base)
	spawn(t, w, defs.VehicleScout, 2, at(w, base, 110, 0))
	scout := spawn(t, w, defs.VehicleTank, 2, at(w, base, 80, 0))
	for range 6 * TickRate {
		w.Step(nil)
	}
	if !(second.Health <= 0) || scout.Health <= 0 {
		t.Errorf("the mine has %.0f, the scout %.0f", second.Health, scout.Health)
	}
}

// The unit cannon turns its barrel to its rally point before it throws, along
// the way the first unit leaves, and everybody who sees it sees where it points.
func TestUnitCannonAims(t *testing.T) {
	w, _, base := repairWorld(t)
	c := spawn(t, w, defs.UnitCannon, 1, at(w, base, 0, 120))
	c.Forward = at(w, base, 200, 120).Sub(c.Pos).ProjectOnPlane(c.Pos.Norm()).Norm()
	c.stock = []protocol.DefID{defs.BotRaider, defs.BotRaider}
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdSetRally, Units: []protocol.EntityID{c.ID}, Body: 1, Pos: at(w, base, -260, 120)}})
	to := at(w, base, -260, 120).Sub(c.Pos).ProjectOnPlane(c.Pos.Norm()).Norm()
	turned, last := 0, c.barrel.dir
	for ; len(w.Projectiles) == 0; turned++ {
		if turned > 8*TickRate {
			t.Fatal("it never throws")
		}
		w.Step(nil)
		if a := c.barrel.dir.AngleTo(last); a > barrelTurn+1e-9 {
			t.Fatalf("the barrel leaps by %v", a)
		}
		last = c.barrel.dir
	}
	if turned < 5*TickRate {
		t.Errorf("half a turn takes %d ticks: faster than 30 degrees a second", turned)
	}
	if c.barrel.dir.AngleTo(to) > 1e-6 {
		t.Error("it throws somewhere else than it points")
	}
	p := &w.Projectiles[0]
	was := p.Pos
	w.Step(nil)
	dir, mouth := c.muzzle()
	if d := w.Projectiles[0].Pos.Sub(was).Norm().AngleTo(dir); d > 0.25 { // it curves, and they spread
		t.Errorf("the unit leaves %.0f degrees off the barrel", d*180/math.Pi)
	}
	if d := was.Sub(mouth); d.Len() > 25 || d.Norm().AngleTo(dir) > 0.25 { // a tick after it left
		t.Errorf("it is %v from the muzzle", d)
	}
	for _, viewer := range []protocol.PlayerID{0, 1} {
		s := w.SnapshotFor(viewer)
		for i := range s.Units {
			if s.Units[i].ID == c.ID && s.Units[i].Aim.Dist(dir) > 1e-9 {
				t.Errorf("viewer %d sees it point at %v, not %v", viewer, s.Units[i].Aim, dir)
			}
		}
	}
}
