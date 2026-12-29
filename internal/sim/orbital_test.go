package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Long-range test guns: identical except whether orbit is in Targets, so a
// test can show that targeting orbit depends on the layer, not on range.
var (
	testSurfaceGun = &defs.Def{ID: "test_surface_gun", Kind: protocol.DefStructure, Layer: protocol.LayerLand, Radius: 5, MaxHealth: 1e6,
		Weapon: defs.Weapon{Damage: 10, Range: 400, Reload: 0.5, ProjectileSpeed: 400,
			TargetLayers: protocol.MaskOf(protocol.LayerLand, protocol.LayerNaval, protocol.LayerAir)}}
	testOrbitalGun = &defs.Def{ID: "test_orbital_gun", Kind: protocol.DefStructure, Layer: protocol.LayerLand, Radius: 5, MaxHealth: 1e6,
		Weapon: defs.Weapon{Damage: 10, Range: 400, Reload: 0.5, ProjectileSpeed: 400,
			TargetLayers: protocol.MaskOf(protocol.LayerOrbital)}}
)

// checkOrbit fails unless u is on the orbital sphere with a unit tangent heading.
func checkOrbit(t *testing.T, w *World, u *Unit) {
	t.Helper()
	b := w.Body(u.Body)
	if d := math.Abs(u.Pos.Len() - OrbitRadius(b)); d > 1e-9 {
		t.Fatalf("tick %d: orbital unit %d is %v off the orbit radius %v", w.Tick(), u.ID, d, OrbitRadius(b))
	}
	if math.Abs(u.Forward.Len()-1) > 1e-6 || math.Abs(u.Forward.Dot(u.Pos.Norm())) > 1e-6 {
		t.Fatalf("tick %d: forward %v not a unit tangent", w.Tick(), u.Forward)
	}
}

// The orbit is well above air (at the highest cruise altitude, over the
// highest ground) and above every bit of ground.
func TestOrbitAboveAirAndGround(t *testing.T) {
	w := New(DefaultConfig())
	b := w.Bodies[0]
	maxGround := slices.Max(b.Terrain.Heights)
	cruise := 0.0
	for _, d := range defs.All {
		cruise = math.Max(cruise, d.CruiseAltitude)
	}
	if top := math.Max(maxGround, b.Terrain.SeaLevel) + cruise; OrbitRadius(b) < top+50 {
		t.Fatalf("orbit radius %v is not well above the highest air altitude %v", OrbitRadius(b), top)
	}
}

// The commander can build an orbital launcher, and a launcher builds both
// orbital units, which appear at orbit altitude on the orbital layer.
func TestLauncherBuildsOrbitalUnitsAtOrbit(t *testing.T) {
	w := New(DefaultConfig())
	allLand(w)
	c := commander(w, 0)
	for _, id := range []protocol.DefID{defs.BotFabricator, defs.VehicleFabricator, defs.Commander} {
		if !slices.Contains(defs.Get(id).Builds, defs.OrbitalLauncher) {
			t.Errorf("%s cannot build the orbital launcher", id)
		}
	}
	build(w, c, defs.OrbitalLauncher, nearDir(w, c.Pos.Norm(), 40), false)
	if len(c.Orders) == 0 {
		t.Fatal("commander rejected the launcher build order")
	}
	if !stepUntil(w, 120*TickRate, func() bool {
		l := structuresOf(w, defs.OrbitalLauncher)
		return len(l) == 1 && l[0].Built >= 1
	}) {
		t.Fatal("commander did not finish the launcher in 120 s")
	}
	launcher := structuresOf(w, defs.OrbitalLauncher)[0]
	queue(w, launcher, defs.OrbitalFighter, 1, false)
	queue(w, launcher, defs.OrbitalLaser, 1, false)
	var got []*Unit
	stepUntil(w, 300*TickRate, func() bool {
		got = got[:0]
		for _, u := range w.Units {
			if u.Layer == protocol.LayerOrbital {
				got = append(got, u)
			}
		}
		return len(got) == 2
	})
	if len(got) != 2 {
		t.Fatalf("launcher produced %d orbital units in 300 s, want 2", len(got))
	}
	if got[0].Def.ID != defs.OrbitalFighter || got[1].Def.ID != defs.OrbitalLaser {
		t.Errorf("produced %s, %s; want fighter then laser", got[0].Def.ID, got[1].Def.ID)
	}
	for _, u := range got {
		checkOrbit(t, w, u)
		if u.Owner != launcher.Owner {
			t.Errorf("%s owned by %d", u.Def.ID, u.Owner)
		}
		if d := u.Pos.Norm().AngleTo(launcher.Pos.Norm()) * w.Bodies[0].Radius; d > 40 {
			t.Errorf("%s spawned %.0f from the launcher", u.Def.ID, d)
		}
	}
}

// An orbital unit flies tangentially at a constant radius, ignoring terrain
// and water, and arrives across a quarter of the planet.
func TestOrbitalMovesAtConstantAltitude(t *testing.T) {
	w := New(DefaultConfig())
	clearUnits(w)
	pl := w.Bodies[0].Terrain
	start := mathx.V3(0.2, 0.9, 0.3).Norm()
	// A target 90° away whose great circle crosses water.
	var target mathx.Vec3
	for k := range 16 {
		a := float64(k) * math.Pi / 8
		e1 := defaultForward(start)
		cand := e1.Scale(math.Cos(a)).Add(start.Cross(e1).Scale(math.Sin(a)))
		if !straightLand(w, start, cand) {
			target = cand
			break
		}
	}
	if target == (mathx.Vec3{}) {
		t.Fatal("setup: no water within 90° in any direction")
	}
	sat := spawn(t, w, defs.OrbitalFighter, 1, start)
	checkOrbit(t, w, sat)
	move(w, sat, target, false)
	sawWater := false
	for i := 0; len(sat.Orders) > 0 && i < 60*TickRate; i++ {
		w.Step(nil)
		checkOrbit(t, w, sat)
		if sat.Cell != pl.CellAt(sat.Pos.Norm()) {
			t.Fatalf("tick %d: cached cell %d, want %d", w.Tick(), sat.Cell, pl.CellAt(sat.Pos.Norm()))
		}
		sawWater = sawWater || pl.Water[sat.Cell]
	}
	if len(sat.Orders) > 0 {
		t.Fatal("orbital unit did not arrive in 60 s")
	}
	if d := sat.Pos.Norm().AngleTo(target) * sat.Pos.Len(); d > 1 {
		t.Fatalf("stopped %.2f from the target", d)
	}
	if !sawWater {
		t.Fatal("setup: the flight never crossed water")
	}
}

// Only weapons with the orbital layer in Targets can hit orbital units: the
// turret, the commander, air fighters and every other existing weapon can't,
// and a long-range surface gun ignores an orbital unit in range while the
// same gun with orbital targets shoots it.
// The Tempest's and the Ballista's missiles and the Skylance reach orbit.
func TestOnlyOrbitalWeaponsTargetOrbit(t *testing.T) {
	w, base := combatWorld()
	sat := spawn(t, w, defs.OrbitalLaser, 2, base)
	for i := range defs.All {
		d := &defs.All[i]
		if d.Weapon.Range <= 0 {
			continue
		}
		u := &Unit{ID: 1 << 30, Def: d, Owner: 1, Body: 1, Layer: d.Layer, Health: 1}
		want := slices.Contains([]protocol.DefID{defs.OrbitalFighter, defs.NavalMissile, defs.OrbitTurret, defs.MissileTower,
			defs.OrbitalPlatform, defs.OrbitalRailgun, defs.OrbitalWarship, defs.OrbitalTitan}, d.ID)
		if got := validTarget(u, sat); got != want {
			t.Errorf("%s may target orbit: %v, want %v", d.ID, got, want)
		}
	}
	turret := spawn(t, w, defs.DefenseTurret, 1, at(w, base, 0, 0))
	gun := w.SpawnUnit(testSurfaceGun, 1, 1, at(w, base, 10, 0))
	if !inRange(gun, sat) {
		t.Fatalf("setup: satellite should be in the long gun's range (%.0f)", gun.Pos.Sub(sat.Pos).Len())
	}
	for range 5 * TickRate {
		w.Step(nil)
		if turret.combat.target == sat.ID || gun.combat.target == sat.ID {
			t.Fatal("a surface weapon targeted an orbital unit")
		}
	}
	if sat.Health != sat.Def.MaxHealth {
		t.Fatalf("orbital unit damaged by surface weapons: %v", sat.Health)
	}
	// Proof the test can fail: the same gun with orbital targets shoots it.
	og := w.SpawnUnit(testOrbitalGun, 1, 1, at(w, base, -10, 0))
	stepUntil(w, 3*TickRate, func() bool { return sat.Health < sat.Def.MaxHealth })
	if sat.Health >= sat.Def.MaxHealth || og.combat.target != sat.ID {
		t.Fatal("an orbital-targeting gun in range did not shoot the satellite")
	}
}

// Orbital fighters shoot enemy orbital units (and kill a laser satellite),
// but ignore a land unit right below them.
func TestOrbitalFighterHitsOrbitOnly(t *testing.T) {
	w, base := combatWorld()
	bot := spawn(t, w, defs.BotFabricator, 2, base)
	f := spawn(t, w, defs.OrbitalFighter, 1, at(w, base, 0, 0))
	for range 3 * TickRate {
		w.Step(nil)
		if f.combat.target != 0 {
			t.Fatalf("orbital fighter targeted %d with no orbital enemy around", f.combat.target)
		}
	}
	if bot.Health != bot.Def.MaxHealth {
		t.Fatal("orbital fighter damaged a land unit")
	}
	sat := spawn(t, w, defs.OrbitalLaser, 2, at(w, base, 40, 0))
	spawn(t, w, defs.OrbitalFighter, 1, at(w, base, 0, 15))
	spawn(t, w, defs.OrbitalFighter, 1, at(w, base, 0, -15))
	if !stepUntil(w, 30*TickRate, gone(w, sat)) {
		t.Fatalf("three orbital fighters did not kill a laser satellite in 30 s (health %.0f)", sat.Health)
	}
}

// A laser satellite hits a land unit below it from orbit, and land units
// (even one with a huge surface+air weapon) can't hit back.
func TestLaserSatelliteHitsLandFromOrbit(t *testing.T) {
	w, base := combatWorld()
	sat := spawn(t, w, defs.OrbitalLaser, 1, base)
	tank := spawn(t, w, defs.VehicleTank, 2, at(w, base, 30, 0))
	cmdr := spawn(t, w, defs.Commander, 2, at(w, base, -30, 0)) // anyLayer weapon, but no orbit
	w.SpawnUnit(testSurfaceGun, 2, 1, at(w, base, 0, 30))
	if !inRange(sat, tank) {
		t.Fatalf("setup: tank should be in the satellite's range (%.0f)", sat.Pos.Sub(tank.Pos).Len())
	}
	// C2: the commander is a priority target, so the satellite shoots it
	// first; with it gone, the tank.
	if !stepUntil(w, 10*TickRate, func() bool { return cmdr.Health < cmdr.Def.MaxHealth }) {
		t.Fatalf("laser satellite did not hit the commander below it in 10 s (target %d)", sat.combat.target)
	}
	w.removeUnit(cmdr.ID)
	if !stepUntil(w, 30*TickRate, gone(w, tank)) {
		t.Fatalf("laser satellite did not kill a tank below it in 30 s (health %.0f)", tank.Health)
	}
	if sat.Health != sat.Def.MaxHealth {
		t.Fatalf("land units damaged an orbital unit: %v", sat.Health)
	}
}

// Separation never mixes layers: an air unit occupying exactly an orbital
// unit's position pushes nothing, while two orbital units on the same spot
// are pushed apart and stay on the orbit.
func TestOrbitalSeparationStaysInLayer(t *testing.T) {
	w := New(DefaultConfig())
	clearUnits(w)
	dir := mathx.V3(0.1, 0.95, 0.2).Norm()
	sat := spawn(t, w, defs.OrbitalFighter, 1, dir)
	plane := w.SpawnUnit(testPlane, 1, 1, dir)
	plane.Pos = sat.Pos // contrived 3D overlap: only the layer keeps them apart
	satPos, planePos := sat.Pos, plane.Pos
	w.separate()
	if sat.Pos != satPos || plane.Pos != planePos {
		t.Fatal("separation pushed units on different layers")
	}
	// Proof the test can fail: a second orbital unit at the same spot is pushed.
	sat2 := spawn(t, w, defs.OrbitalFighter, 1, dir)
	for range 40 {
		w.separate()
		checkOrbit(t, w, sat)
		checkOrbit(t, w, sat2)
	}
	if d := sat.Pos.Sub(sat2.Pos).Len(); d < sat.Def.Radius*2*0.9 {
		t.Fatalf("overlapping orbital units only %.2f apart", d)
	}
}

// Orbital units keep the sim deterministic.
func TestOrbitalDeterminism(t *testing.T) {
	run := func() uint64 {
		w, base := combatWorld()
		for i := range 6 {
			spawn(t, w, defs.OrbitalFighter, 1, at(w, base, float64(i)*8, 0))
			spawn(t, w, defs.OrbitalFighter, 2, at(w, base, float64(i)*8, 60))
			spawn(t, w, defs.VehicleTank, 2, at(w, base, float64(i)*8, -40))
		}
		spawn(t, w, defs.OrbitalLaser, 1, at(w, base, 0, -20))
		var ids []protocol.EntityID
		for _, u := range w.Units {
			if u.Layer == protocol.LayerOrbital && u.Owner == 1 {
				ids = append(ids, u.ID)
			}
		}
		w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdAttackMove, Units: ids, Body: 1, Pos: at(w, base, 0, 80)}})
		for range 600 {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("state differs: %x vs %x", a, b)
	}
}

// The Skylance shoots satellites down and leaves the ground alone; the Ballista
// hits both, but not aircraft (R9).
func TestDefencesAgainstOrbit(t *testing.T) {
	for _, c := range []struct {
		turret, foe protocol.DefID
		hits        bool
	}{
		{defs.OrbitTurret, defs.OrbitalLaser, true},
		{defs.OrbitTurret, defs.EnergyPlant, false},
		{defs.MissileTower, defs.OrbitalLaser, true},
		{defs.MissileTower, defs.EnergyPlant, true},
		{defs.MissileTower, defs.AirBomber, false},
	} {
		w, base := flatWorld()
		spawn(t, w, c.turret, 1, base)
		foe := spawn(t, w, c.foe, 2, at(w, base, 120, 0))
		d := *foe.Def
		d.Weapon, d.Speed = defs.Weapon{}, 0
		foe.Def = &d
		see(w)
		for range 8 * TickRate {
			w.Step(nil)
		}
		if hit := gone(w, foe)() || foe.Health < foe.Def.MaxHealth; hit != c.hits {
			t.Errorf("%s at %s: hit %v", c.turret, c.foe, hit)
		}
	}
}
