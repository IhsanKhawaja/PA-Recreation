package ai

import (
	"math"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// attacks returns the CmdAttack commands in cmds that order unit id.
func attacksBy(cmds []protocol.Command, id protocol.EntityID) []protocol.Command {
	var out []protocol.Command
	for _, c := range cmds {
		if c.Kind == protocol.CmdAttack && slices.Contains(c.Units, id) {
			out = append(out, c)
		}
	}
	return out
}

// A laser satellite takes out enemy turrets and factories near its path to
// the enemy commander (or near the commander) before the commander: the one
// closest to it first. Structures off the path are left alone. When the
// commander moves, it re-aims at defenses near the new position; while on a
// target that still qualifies it is not re-ordered.
func TestAILaserTargetsDefensesFirst(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.unit(1).Pos = sc.at(1200, 0) // enemy commander, not antipodal (path well defined)
	sc.addOrbital(2, 10, defs.OrbitalLaser, sc.at(40, 0), 0)
	sc.add(1, 60, defs.BotFactory, sc.at(300, 1.5), 0)      // off the path, closest to the laser
	sc.add(1, 61, defs.VehicleFactory, sc.at(600, 0.08), 0) // on the path
	sc.add(1, 62, defs.DefenseTurret, sc.at(1150, 0.1), 0)  // near the commander
	sc.add(1, 63, defs.MetalExtractor, sc.at(500, 0.02), 0) // on the path, but neither armed nor a factory
	sc.add(1, 64, defs.EnergyPlant, sc.at(1180, -0.05), 0)  // near the commander, same
	want := func(tick uint64, target protocol.EntityID) {
		t.Helper()
		got := attacksBy(p.Think(sc.snap(tick)), 10)
		if len(got) != 1 || got[0].Target != target {
			t.Fatalf("tick %d: want laser 10 to attack %d, got %+v", tick, target, got)
		}
		sc.unit(10).Orders = 1
	}
	want(reaimEvery, 61)
	if got := attacksBy(p.Think(sc.snap(2*reaimEvery)), 10); len(got) != 0 {
		t.Fatalf("laser on a target that still qualifies was re-ordered: %+v", got)
	}
	sc.remove(61)
	sc.unit(10).Orders = 0 // the sim drops an attack on a dead target
	want(3*reaimEvery, 62)
	sc.remove(62)
	want(4*reaimEvery, 1)
	// The commander walks off; a turret stands near its new position.
	sc.unit(1).Pos = sc.at(1100, -0.9)
	sc.add(1, 65, defs.DefenseTurret, sc.at(1050, -0.95), 0)
	want(5*reaimEvery, 65)
}

// BAL-1 stalemate breaker: from strikeCommanderAfter on, a laser satellite
// that sees the enemy commander shoots it, even with defenses on its path;
// before that it takes the defenses first (as above). Out of sight, it still
// flies to where the commander is believed to be.
func TestAILaserSnipesCommanderInLongGames(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.unit(1).Pos = sc.at(1200, 0)
	sc.addOrbital(2, 10, defs.OrbitalLaser, sc.at(40, 0), 0)
	sc.add(1, 61, defs.VehicleFactory, sc.at(600, 0.08), 0) // on the path
	sc.add(1, 62, defs.DefenseTurret, sc.at(1150, 0.1), 0)  // near the commander
	before := uint64(strikeCommanderAfter - reaimEvery)
	if got := attacksBy(p.Think(sc.snap(before)), 10); len(got) != 1 || got[0].Target != 61 {
		t.Fatalf("tick %d (before the breaker): want laser 10 on the factory 61, got %+v", before, got)
	}
	sc.unit(10).Orders = 1
	if got := attacksBy(p.Think(sc.snap(strikeCommanderAfter)), 10); len(got) != 1 || got[0].Target != 1 {
		t.Fatalf("tick %d: want laser 10 to attack the enemy commander 1, got %+v", uint64(strikeCommanderAfter), got)
	}
}

// The AI's orbital fighters escort its laser satellites while no enemy
// orbital unit needs hunting, and go after one as soon as it shows up.
func TestAIOrbitalFightersEscortSatellites(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.addOrbital(2, 10, defs.OrbitalLaser, sc.at(300, 0), 1)
	sc.addOrbital(2, 11, defs.OrbitalFighter, sc.at(30, 1), 0)
	sc.addOrbital(2, 12, defs.OrbitalFighter, sc.at(30, 2), 0)
	got := army(p.Think(sc.snap(reaimEvery)))
	var escort *protocol.Command
	for i := range got {
		if slices.Contains(got[i].Units, 11) {
			escort = &got[i]
		}
	}
	if escort == nil || escort.Kind != protocol.CmdAttackMove || !slices.Equal(escort.Units, []protocol.EntityID{11, 12}) ||
		dist(escort.Pos, sc.unit(10).Pos) > 1 {
		t.Fatalf("want fighters 11, 12 to attack-move to satellite 10 at %v, got %+v", sc.unit(10).Pos, got)
	}
	sc.unit(11).Orders, sc.unit(12).Orders = 1, 1
	for _, c := range army(p.Think(sc.snap(reaimEvery + ThinkEvery))) {
		if slices.Contains(c.Units, 11) {
			t.Fatalf("escort on course re-ordered: %+v", c)
		}
	}
	// An enemy satellite comes close: the fighters hunt it instead.
	sc.addOrbital(1, 50, defs.OrbitalLaser, sc.at(450, 3), 0)
	got = army(p.Think(sc.snap(2 * reaimEvery)))
	hunted := false
	for _, c := range got {
		if slices.Contains(c.Units, 11) && dist(c.Pos, sc.unit(50).Pos) < 1 {
			hunted = true
		}
	}
	if !hunted {
		t.Fatalf("enemy satellite: want fighter 11 to go after it, got %+v", got)
	}
}

// Air fighters escort a wave that has bombers (following the bombers) while
// no air threat is at the base, and come back to defend when one shows up.
func TestAIFightersEscortBombers(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	for i := range unitsFor(defs.AirBomber) {
		sc.add(2, protocol.EntityID(20+i), defs.AirBomber, sc.at(20, float64(i)), 0)
	}
	sc.add(2, 30, defs.AirFighter, sc.at(25, 0), 0)
	got := army(p.Think(sc.snap(0)))
	if len(got) != 1 || slices.Contains(got[0].Units, 30) {
		t.Fatalf("want a bomber wave without the fighter, got %+v", got)
	}
	for i := range unitsFor(defs.AirBomber) {
		sc.unit(protocol.EntityID(20 + i)).Orders = 1
		sc.unit(protocol.EntityID(20 + i)).Pos = sc.at(400, 0.1*float64(i))
	}
	got = army(p.Think(sc.snap(reaimEvery)))
	var escort *protocol.Command
	for i := range got {
		if slices.Contains(got[i].Units, 30) {
			escort = &got[i]
		}
	}
	if escort == nil || escort.Kind != protocol.CmdAttackMove || dist(escort.Pos, sc.unit(20).Pos) > 1 {
		t.Fatalf("want fighter 30 to escort bomber 20 at %v, got %+v", sc.unit(20).Pos, got)
	}
	sc.unit(30).Orders = 1
	sc.unit(30).Pos = sc.at(380, 0)
	// Enemy bombers at the base: the fighter comes back for them.
	sc.add(1, 50, defs.AirBomber, sc.at(100, math.Pi), 0)
	got = army(p.Think(sc.snap(reaimEvery + ThinkEvery)))
	defended := false
	for _, c := range got {
		if slices.Contains(c.Units, 30) && dist(c.Pos, sc.unit(50).Pos) < 1 {
			defended = true
		}
	}
	if !defended {
		t.Fatalf("air threat at the base: want fighter 30 to defend, got %+v", got)
	}
}
