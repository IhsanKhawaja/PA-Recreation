package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// lasting makes u live for ever, so that hits on it can be counted.
func lasting(u *Unit) *Unit {
	d := *u.Def
	d.MaxHealth, d.Weapon = 1e6, defs.Weapon{}
	u.Def, u.Health = &d, 1e6
	return u
}

// A bomber that turns this way and that all the time takes most of what is shot at
// it, from everything that is made against aircraft. It took one missile in fifteen
// when they flew straight.
func TestAntiAirHitsAWeavingBomber(t *testing.T) {
	for _, id := range []protocol.DefID{defs.AATurret, defs.AdvAATurret, defs.VehicleAA, defs.VehicleFlak, defs.BotAA, defs.Commander, defs.NavalFrigate, defs.NavalMissile} {
		w, base := flatWorld()
		gun := spawn(t, w, id, 1, base)
		wp := &gun.Def.Weapon
		if gun.Def.Second.TargetLayers == protocol.MaskOf(protocol.LayerAir) {
			wp = &gun.Def.Second
		}
		b := lasting(spawn(t, w, defs.AirBomber, 2, at(w, base, -100, 30)))
		could := 0.0
		x := -100.0
		for i := range 160 {
			if i%15 == 0 {
				side := 90.0
				if i/15%2 == 1 {
					side = -90
				}
				x += 35
				move(w, b, at(w, base, x+60, 30+side), false)
			}
			w.Step(nil)
			if b.rangePos().Sub(gun.Pos).Len() < wp.Range {
				could += wp.DPS() * TickDT
			}
		}
		if share := (1e6 - b.Health) / could; share < 0.3 { // the Sentinel only gets off a few
			t.Errorf("%s: %.0f%% of its fire hit", id, 100*share)
		}
	}
}

// Only aircraft are chased: the Sentinel's shells at a ship that turns back still miss.
func TestOnlyAircraftAreChased(t *testing.T) {
	w, base := flatWorld()
	ship := spawn(t, w, defs.NavalFrigate, 1, base)
	car := spawn(t, w, defs.VehicleScout, 2, at(w, base, 90, 0))
	plane := spawn(t, w, defs.AirBomber, 2, at(w, base, 90, 40))
	w.buildCombatGrid()
	w.fire(ship, car)
	w.fire(ship, plane)
	if a, b := w.Projectiles[0].homes(), w.Projectiles[1].homes(); a || !b {
		t.Errorf("homes in on the car: %v, on the bomber: %v", a, b)
	}
}

// A missile turns no faster than it can, and one that has lost its target is soon gone.
func TestMissileTurnsAndGivesUp(t *testing.T) {
	w, base := flatWorld()
	gun := spawn(t, w, defs.VehicleAA, 1, base)
	b := lasting(spawn(t, w, defs.AirBomber, 2, at(w, base, 100, 0)))
	d := *gun.Def
	d.Weapon.Homing = 1
	gun.Def = &d
	w.buildCombatGrid()
	w.fire(gun, b)
	id := w.Projectiles[0].ID
	gun.Def = defs.Get(defs.EnergyPlant) // no more of them
	w.place(b, w.Body(1), at(w, base, -100, 60), b.Forward)
	last := w.Projectiles[0].Dir
	for range 10 {
		w.Step(nil)
		p := shotByID(w, id)
		if p == nil {
			t.Fatal("it is gone")
		}
		if a := last.AngleTo(p.Dir); a < 0.04 || a > 0.051 {
			t.Errorf("it turned by %.3f in a tick, want 0.05", a)
		}
		last = p.Dir
	}
	b.Health = 0
	if !stepUntil(w, homingLost+2, func() bool { return shotByID(w, id) == nil }) {
		t.Error("it flies on without a target")
	}
}

// Flak goes off beside a target that it misses, and hurts everybody around it, but
// nobody on the ground and none of its own.
func TestFlakBurstsBesideItsTarget(t *testing.T) {
	w, base := flatWorld()
	gun := spawn(t, w, defs.VehicleFlak, 1, base)
	b := lasting(spawn(t, w, defs.AirBomber, 2, at(w, base, 80, 0)))
	near := lasting(spawn(t, w, defs.AirBomber, 2, at(w, base, 80, 35)))
	own := lasting(spawn(t, w, defs.AirBomber, 1, at(w, base, 80, -35)))
	below := lasting(spawn(t, w, defs.VehicleTank, 2, at(w, base, 80, 5)))
	w.buildCombatGrid()
	w.fire(gun, b)
	gun.Def = defs.Get(defs.EnergyPlant)
	w.place(b, w.Body(1), at(w, base, 80, 18), b.Forward) // out of the way
	if !stepUntil(w, TickRate, func() bool { return len(w.Projectiles) == 0 }) {
		t.Fatal("it never went off")
	}
	hurt := func(u *Unit) float64 { return 1e6 - u.Health }
	if hurt(b) != 10 || hurt(near) != 10 || hurt(own) != 0 || hurt(below) != 0 {
		t.Errorf("damage to the target %.0f, one beside it %.0f, a friend %.0f, a tank below %.0f", hurt(b), hurt(near), hurt(own), hurt(below))
	}
}

func TestTurnDir(t *testing.T) {
	x, y := mathx.V3(1, 0, 0), mathx.V3(0, 1, 0)
	if d := turnDir(x, y, 0.1); d.AngleTo(x) < 0.0999 || d.AngleTo(x) > 0.1001 || d.Y <= 0 {
		t.Errorf("turned to %v", d)
	}
	if d := turnDir(x, y, 2); d != y {
		t.Errorf("overshot to %v", d)
	}
	if d := turnDir(x, x.Neg(), 0.1); d.AngleTo(x) < 0.0999 || d.AngleTo(x) > 0.1001 {
		t.Errorf("from behind: %v", d)
	}
}
