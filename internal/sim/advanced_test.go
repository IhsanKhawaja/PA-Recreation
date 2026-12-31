package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Every advanced combat unit and turret does what it is for: it destroys its
// typical target, placed as far away as it should manage, in time.
func TestAdvancedWeapons(t *testing.T) {
	for _, c := range []struct {
		unit, foe protocol.DefID
		dist      float64
		seconds   int
	}{
		{defs.BotAssault, defs.VehicleTank, 100, 6},
		{defs.BotSniper, defs.VehicleTank, 190, 8},
		{defs.BotSniper, defs.AirBomber, 150, 8},
		{defs.VehicleAssault, defs.DefenseTurret, 115, 10},
		{defs.VehicleMortar, defs.DefenseTurret, 250, 30},
		{defs.VehicleFlame, defs.DefenseTurret, 45, 6},
		{defs.AdvTurret, defs.VehicleAssault, 110, 6},
		{defs.AdvAATurret, defs.AirBomber, 110, 6},
		{defs.AdvArtillery, defs.DefenseTurret, 560, 40},
		{defs.AirGunship, defs.VehicleTank, 80, 12},
		{defs.AdvAirFighter, defs.AirBomber, 100, 8},
		{defs.AdvAirBomber, defs.DefenseTurret, 60, 15},
		{defs.NavalMissile, defs.VehicleAssault, 240, 14},
		{defs.NavalMissile, defs.OrbitalFighter, 200, 14},
		{defs.NavalMissile, defs.AdvAirBomber, 200, 20},
		{defs.NavalBattleship, defs.DefenseTurret, 380, 25},
		{defs.BotTitan, defs.VehicleAssault, 85, 8},
		{defs.VehicleTitan, defs.DefenseTurret, 380, 25},
		{defs.AirTitan, defs.AdvAirBomber, 80, 8},
		{defs.AirTitan, defs.DefenseTurret, 80, 8},
	} {
		w, base := flatWorld()
		u := spawn(t, w, c.unit, 1, base)
		spawn(t, w, defs.EnergyStorage, 1, at(w, base, -80, 0))
		w.Players[0].Energy.Stored = 3e5
		foe := spawn(t, w, c.foe, 2, at(w, base, c.dist, 0))
		d := *foe.Def
		d.Weapon, d.Speed = defs.Weapon{}, 0 // it only has to die
		foe.Def = &d
		spawn(t, w, defs.AirFighter, 1, at(w, base, c.dist, 60)).Def = &defs.Def{Kind: protocol.DefUnit, Radius: 1, MaxHealth: 1, VisionRadius: 150} // sees for it
		see(w)
		if !stepUntil(w, c.seconds*TickRate, gone(w, foe)) {
			t.Errorf("%s did not destroy a %s at %.0f in %d s: health %.0f, target %d, %d shots in flight", c.unit, c.foe, c.dist, c.seconds, foe.Health, u.combat.target, len(w.Projectiles))
		}
	}
}

// TestMissileMovingAircraft: a Tempest hits aircraft that fly past, most of
// the time, not only ones that hang still.
func TestMissileMovingAircraft(t *testing.T) {
	for _, foe := range []protocol.DefID{defs.AirBomber, defs.AirFighter, defs.AirGunship, defs.AirFabricator} {
		w, base := flatWorld()
		u := spawn(t, w, defs.NavalMissile, 1, base)
		big := *u.Def
		big.Second = defs.Weapon{} // only the big missile
		u.Def = &big
		f := spawn(t, w, foe, 2, at(w, base, -200, 120))
		d := *f.Def
		d.Weapon, d.MaxHealth = defs.Weapon{}, 1e6
		f.Def, f.Health = &d, 1e6
		spawn(t, w, defs.AirFighter, 1, at(w, base, 0, 100)).Def = &defs.Def{Kind: protocol.DefUnit, Radius: 1, MaxHealth: 1, VisionRadius: 400}
		f.Orders = []Order{{Kind: OrderMove, Body: f.Body, Pos: at(w, base, 250, 120)}}
		see(w)
		shots, last := 0, len(w.Projectiles)
		for range 40 * TickRate {
			w.Step(nil)
			if n := len(w.Projectiles); n > last {
				shots++
			}
			last = len(w.Projectiles)
			if len(f.Orders) == 0 {
				break
			}
		}
		hits := int(math.Round((1e6 - f.Health) / u.Def.Weapon.Damage))
		if shots == 0 || float64(hits) < float64(shots-1)*0.7 {
			t.Errorf("%s: %d hits of %d shots", foe, hits, shots)
		}
	}
}

// TestBomberKeepsItsLoad: a target that drives off costs the Stormcrow a few
// bombs, not a whole new load each time it slips out of range.
func TestBomberKeepsItsLoad(t *testing.T) {
	w, base := flatWorld()
	u := spawn(t, w, defs.AdvAirBomber, 1, base)
	w.Players[0].Energy.Stored = 3e5
	f := spawn(t, w, defs.VehicleTank, 2, at(w, base, 60, 0))
	d := *f.Def
	d.Weapon, d.MaxHealth = defs.Weapon{}, 1e6
	f.Def, f.Health = &d, 1e6
	f.Orders = []Order{{Kind: OrderMove, Body: f.Body, Pos: at(w, base, 600, 0)}}
	see(w)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttack, Units: []protocol.EntityID{u.ID}, Target: f.ID}})
	drops, last := 0, int32(0)
	for range 40 * TickRate {
		w.Players[0].Energy.Stored = 3e5
		w.Step(nil)
		if u.combat.cooldown > last {
			drops++
		}
		last = u.combat.cooldown
	}
	if drops < 16 {
		t.Errorf("%d bombs in 40 s at a tank driving away, want 16", drops)
	}
}

// TestDryBomberFliesOn: without energy an attack-moving bomber carries on
// instead of hanging over the first enemy it meets.
func TestDryBomberFliesOn(t *testing.T) {
	w, base := flatWorld()
	u := spawn(t, w, defs.AdvAirBomber, 1, base)
	w.Players[0].Energy.Stored = 0
	f := spawn(t, w, defs.DefenseTurret, 2, at(w, base, 120, 0))
	f.Def = &defs.Def{Kind: protocol.DefStructure, Radius: 5, MaxHealth: 1e6}
	see(w)
	to := at(w, base, 400, 0)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: []protocol.EntityID{u.ID}, Pos: to, Body: u.Body}})
	for range 40 * TickRate {
		w.Players[0].Energy.Stored = 0
		w.Step(nil)
	}
	if len(u.Orders) != 0 {
		t.Errorf("still on its way after 40 s: %+v", u.Orders)
	}
}
