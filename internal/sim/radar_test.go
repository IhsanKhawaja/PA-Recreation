package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/vision"
)

// radarWorld has a powered radar of player 1 in the middle.
func radarWorld(t *testing.T) (*World, *Unit, func(x, z float64, def protocol.DefID) *Unit) {
	w, base := flatWorld()
	radar := spawn(t, w, defs.Radar, 1, base)
	spawn(t, w, defs.EnergyPlant, 1, at(w, base, -40, 0))
	return w, radar, func(x, z float64, def protocol.DefID) *Unit { return spawn(t, w, def, 2, at(w, base, x, z)) }
}

func see(w *World) {
	for range vision.Interval + 1 {
		w.Step(nil)
	}
}

// An enemy inside radar and outside vision is a blip: a position, no type.
// Vision shows the unit itself. The owner of the unit gets no blip.
func TestRadarBlips(t *testing.T) {
	w, _, enemy := radarWorld(t)
	far := enemy(300, 0, defs.BotFabricator)
	near := enemy(60, 0, defs.BotFabricator)
	enemy(480, 0, defs.BotFabricator) // beyond the radar
	plane := enemy(0, 350, defs.AirFabricator)
	enemy(-300, 0, defs.OrbitalFighter) // above radar
	see(w)
	s := w.SnapshotFor(1)
	want := []protocol.BlipState{{Body: 1, Pos: far.Pos}, {Body: 1, Pos: plane.Pos}}
	if want[0].Pos.X > want[1].Pos.X { // sorted by position, not by who was built first
		want[0], want[1] = want[1], want[0]
	}
	if len(s.Blips) != 2 || s.Blips[0] != want[0] || s.Blips[1] != want[1] {
		t.Fatalf("blips %+v, want %+v", s.Blips, want)
	}
	for _, u := range s.Units {
		if u.ID == far.ID {
			t.Error("a radar contact came through as a unit")
		}
	}
	if w.unitVisibleTo(1, near) != true {
		t.Fatal("setup: the near unit should be in vision")
	}
	if b := w.SnapshotFor(2).Blips; b != nil {
		t.Errorf("player 2 has no radar but gets %+v", b)
	}
	if b := w.Snapshot().Blips; b != nil {
		t.Errorf("the spectator sees everything already, but gets %+v", b)
	}
}

// No blips without the radar: destroyed, unfinished, or short of energy.
func TestRadarNeedsPower(t *testing.T) {
	w, radar, enemy := radarWorld(t)
	enemy(300, 0, defs.BotFabricator)
	see(w)
	blips := func() int { return len(w.SnapshotFor(1).Blips) }
	if blips() != 1 {
		t.Fatal("setup: no blip")
	}
	if d := w.Players[0].Energy.Demand; d != radar.Def.EnergyUse {
		t.Errorf("energy demand %v, want the radar's %v", d, radar.Def.EnergyUse)
	}
	radar.Built = 0.5
	see(w)
	if blips() != 0 {
		t.Error("an unfinished radar works")
	}
	radar.Built = 1
	for _, u := range w.Units { // blow up the power plant
		if u.Def.ID == defs.EnergyPlant {
			u.Health = 0
		}
	}
	w.Players[0].Energy.Stored = 0
	see(w)
	if blips() != 0 {
		t.Error("the radar works without energy")
	}
	spawn(t, w, defs.EnergyPlant, 1, at(w, radar.Pos.Norm(), 0, 40))
	see(w)
	if blips() != 1 {
		t.Error("the radar did not come back on")
	}
	radar.Health = 0
	see(w)
	if blips() != 0 {
		t.Error("a destroyed radar still works")
	}
}

// A structure the team remembers is a ghost, not a blip on top of one.
func TestRadarLeavesGhostsAlone(t *testing.T) {
	w, radar, enemy := radarWorld(t)
	enemy(300, 0, defs.EnergyPlant)
	hidden := enemy(0, 300, defs.EnergyPlant)
	scout := spawn(t, w, defs.AirFighter, 1, at(w, radar.Pos.Norm(), 290, 0))
	see(w)
	w.removeUnit(scout.ID)
	see(w)
	s := w.SnapshotFor(1)
	if len(s.Ghosts) != 1 || len(s.Blips) != 1 || s.Blips[0].Pos != hidden.Pos {
		t.Errorf("%d ghosts, blips %+v; want the seen plant as a ghost and the other as a blip", len(s.Ghosts), s.Blips)
	}
}

// The Artillery Turret takes down a Laser Tower far outside the tower's reach,
// and only while there is energy for its shells.
func TestArtilleryTurret(t *testing.T) {
	for _, power := range []bool{true, false} {
		w, base := flatWorld()
		spawn(t, w, defs.Artillery, 1, base)
		spawn(t, w, defs.AirFighter, 1, at(w, base, 150, 30)) // sees for it
		if power {
			spawn(t, w, defs.EnergyStorage, 1, at(w, base, -60, 0))
			w.Players[0].Energy.Stored = 1e5
		}
		tower := spawn(t, w, defs.DefenseTurret, 2, at(w, base, 200, 0))
		if fell := stepUntil(w, 60*TickRate, gone(w, tower)); fell != power {
			t.Errorf("energy %v: tower gone %v (health %.0f)", power, fell, tower.Health)
		}
	}
}

// The line between on and off is RadarSupply.
func TestRadarSupplyThreshold(t *testing.T) {
	for _, c := range []struct {
		income float64
		want   int
	}{{0.88, 0}, {0.92, 1}} {
		w, _, enemy := radarWorld(t)
		enemy(300, 0, defs.BotFabricator)
		see(w)
		for _, u := range w.Units {
			if u.Def.ID == defs.EnergyPlant {
				d := *u.Def
				d.Production.Energy = c.income * defs.Get(defs.Radar).EnergyUse
				u.Def = &d
			}
		}
		w.Players[0].Energy.Stored = 0
		see(w)
		if n := len(w.SnapshotFor(1).Blips); n != c.want {
			t.Errorf("at %.0f%% supply: %d blips, want %d", 100*c.income, n, c.want)
		}
	}
}

// Artillery firing at what its team can't see: the owner learns which way it
// aims, and no ID from the turret or its shells.
func TestArtilleryHidesItsTarget(t *testing.T) {
	w, base := flatWorld()
	gun := spawn(t, w, defs.Artillery, 1, base)
	spawn(t, w, defs.EnergyStorage, 1, at(w, base, -60, 0))
	w.Players[0].Energy.Stored = 1e5
	far := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 220, 0))
	for range 3 * TickRate {
		w.Step(nil)
	}
	if len(w.Projectiles) != 0 || gun.combat.target != 0 {
		t.Error("it aims at what nobody has found")
	}
	spawn(t, w, defs.Radar, 1, at(w, base, 0, 60))
	spawn(t, w, defs.EnergyPlant, 1, at(w, base, 0, -60))
	if !stepUntil(w, 5*TickRate, func() bool { return len(w.Projectiles) > 0 }) {
		t.Fatal("it never fired")
	}
	s := w.SnapshotFor(1)
	if s.Projectiles[0].Target != 0 {
		t.Error("the shell names its hidden target")
	}
	for _, u := range s.Units {
		if u.ID == gun.ID && (u.WeaponTarget != 0 || u.Aim.ProjectOnPlane(gun.Pos.Norm()).Norm().Dot(far.Pos.Sub(gun.Pos).ProjectOnPlane(gun.Pos.Norm()).Norm()) < 0.999) {
			t.Errorf("weapon target %d, aim %v", u.WeaponTarget, u.Aim)
		}
	}
}

// A radar far beyond what the player's plants make stays off and costs
// nothing; a smaller one beside it works.
func TestRadarBeyondTheIncome(t *testing.T) {
	w, _, enemy := radarWorld(t)
	enemy(400, 0, defs.BotFabricator)
	see(w)
	use, blips := w.Players[0].upkeep, len(w.SnapshotFor(1).Blips)
	if use != defs.Get(defs.Radar).EnergyUse || blips != 1 {
		t.Fatalf("setup: upkeep %v, %d blips", use, blips)
	}
	big := *defs.Get(defs.AdvRadar)
	big.VisionRadius = 1 // it must not see the enemy itself
	if w.SpawnUnit(&big, 1, 1, w.Units[0].Pos) == nil {
		t.Fatal("no room")
	}
	see(w)
	if w.Players[0].upkeep != use || len(w.SnapshotFor(1).Blips) != blips {
		t.Errorf("with a radar it can't run: upkeep %v, %d blips; want %v and %d", w.Players[0].upkeep, len(w.SnapshotFor(1).Blips), use, blips)
	}
}
