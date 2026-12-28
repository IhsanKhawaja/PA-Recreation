package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The rest of the basic roster beats what it is for, starting out of range.
func TestBasicRoster(t *testing.T) {
	for _, c := range []struct {
		unit protocol.DefID
		n    int
		foe  protocol.DefID
		dist float64
		secs int
	}{
		{defs.BotTesla, 2, defs.VehicleTank, 90, 20},
		{defs.BotAA, 3, defs.AirBomber, 90, 20},
		{defs.BotBomb, 6, defs.DefenseTurret, 70, 10},
		{defs.VehicleRaider, 3, defs.BotRaider, 90, 15},
		{defs.VehicleRaider, 4, defs.AirFighter, 90, 25},
		{defs.VehicleInferno, 2, defs.DefenseTurret, 60, 25},
		{defs.NavalScout, 2, defs.BotRaider, 100, 20},
	} {
		w, base := flatWorld()
		spawn(t, w, defs.EnergyStorage, 1, at(w, base, -80, 0))
		w.Players[0].Energy.Stored = 5000
		var ids []protocol.EntityID
		for i := range c.n {
			ids = append(ids, spawn(t, w, c.unit, 1, at(w, base, 0, float64(i)*16-16)).ID)
		}
		foe := spawn(t, w, c.foe, 2, at(w, base, c.dist, 0))
		see(w)
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids, Body: 1, Pos: at(w, base, c.dist+60, 0)}})
		if !stepUntil(w, c.secs*TickRate, gone(w, foe)) {
			t.Errorf("%d %s against a %s: it still has %.0f health", c.n, c.unit, c.foe, foe.Health)
		}
	}
}

// A Firecracker takes itself with its victims, once, and leaves no wreck; shot
// on the way it hurts nobody.
func TestSelfDestruct(t *testing.T) {
	w, base := flatWorld()
	b := spawn(t, w, defs.BotBomb, 1, base)
	near, far, friend := spawn(t, w, defs.VehicleTank, 2, at(w, base, 14, 0)), spawn(t, w, defs.VehicleTank, 2, at(w, base, 45, 0)), spawn(t, w, defs.VehicleTank, 1, at(w, base, 0, 12))
	for _, u := range []*Unit{near, far, friend} {
		d := *u.Def
		d.Weapon, d.Speed, d.MaxHealth = defs.Weapon{}, 0, 5000
		u.Def, u.Health = &d, 5000
	}
	see(w)
	for range TickRate {
		w.Step(nil)
	}
	if w.Unit(b.ID) != nil || w.Wreck(b.ID) != nil {
		t.Error("the Firecracker is still there")
	}
	if near.Health != 4400 || far.Health != 5000 || friend.Health != 5000 {
		t.Errorf("health %v near, %v far, %v friend; want 4400, 5000, 5000", near.Health, far.Health, friend.Health)
	}
	b = spawn(t, w, defs.BotBomb, 1, at(w, base, 0, 0))
	near.Pos = at(w, base, 14, 0)
	b.Orders = []Order{{Kind: OrderMove, Body: 1, Pos: at(w, base, -200, 0)}} // walking away, so it doesn't go off by itself
	w.hit(b, 1000, 2, near.ID)
	h := near.Health
	for range TickRate {
		w.Step(nil)
	}
	if w.Unit(b.ID) != nil || near.Health != h {
		t.Error("one that is shot goes off")
	}
}

// A Firecracker's shot is in one snapshot, for the client to draw; ten of them
// use no more than it takes; big targets get the full damage; and on a plain
// move they leave alone what they pass.
func TestFirecrackers(t *testing.T) {
	for _, c := range []struct {
		foe  protocol.DefID
		most int
	}{{defs.BotHeavy, 1}, {defs.VehicleTank, 1}, {defs.DefenseTurret, 3}, {defs.BotFactory, 10}} {
		w, base := flatWorld()
		var ids []protocol.EntityID
		for i := range 10 {
			ids = append(ids, spawn(t, w, defs.BotBomb, 1, at(w, base, float64(i%2)*7, float64(i/2)*7-14)).ID)
		}
		foe := spawn(t, w, c.foe, 2, at(w, base, 50, 0))
		d := *foe.Def
		d.Weapon, d.Speed = defs.Weapon{}, 0
		foe.Def = &d
		see(w)
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: ids, Target: foe.ID}})
		shown := map[protocol.ProjectileID]bool{}
		for range 15 * TickRate {
			w.Step(nil)
			for _, p := range w.SnapshotFor(1).Projectiles {
				shown[p.ID] = true
			}
		}
		used := 0
		for _, id := range ids {
			if w.Unit(id) == nil {
				used++
			}
		}
		if w.Unit(foe.ID) != nil || used > c.most || len(shown) != used {
			t.Errorf("%s: %d used, want %d at most; %d shown; it has %.0f health left", c.foe, used, c.most, len(shown), foe.Health)
		}
	}
	w, base := flatWorld()
	b := spawn(t, w, defs.BotBomb, 1, base)
	foe := spawn(t, w, defs.MetalExtractor, 2, at(w, base, 60, 12))
	see(w)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{b.ID}, Body: 1, Pos: at(w, base, 150, 0)}})
	for range 10 * TickRate {
		w.Step(nil)
	}
	if w.Unit(b.ID) == nil || foe.Health < foe.Def.MaxHealth {
		t.Error("it went off on a plain move")
	}
}
