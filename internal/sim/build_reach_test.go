package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// pocketScene rebuilds the base of seed 43 (simbench sweep, tick ~9400) around
// a commander: an energy plant and a turret it overlaps, with a factory on
// each side, and the site of an orbital launcher right at the edge of its
// build range (51.4 away, reach 40 + 13 = 53), on the far side of the gap
// between the plant and the turret. Coordinates are surface offsets in the
// commander's tangent frame, x toward the site.
func pocketScene(t *testing.T) (w *World, c *Unit, site *Unit) {
	t.Helper()
	w, base, c := pocketBase(t)
	build(w, c, defs.OrbitalLauncher, at(w, base, 51.4, 0), false)
	ls := structuresOf(w, defs.OrbitalLauncher)
	if len(ls) != 1 {
		t.Fatalf("test setup: want the launcher placed on the first tick, got %d (orders %+v)", len(ls), c.Orders)
	}
	return w, c, ls[0]
}

// pocketBase is pocketScene without the launcher: the commander at base and
// the four structures around it.
func pocketBase(t *testing.T) (w *World, base mathx.Vec3, c *Unit) {
	t.Helper()
	w, base = combatWorld()
	c = spawn(t, w, defs.Commander, 1, base)
	for _, s := range []struct {
		def  protocol.DefID
		x, y float64
	}{
		{defs.EnergyPlant, -0.5, 13.3},
		{defs.DefenseTurret, 11.3, -3.4},
		{defs.AirFactory, -16.5, -22.6},
		{defs.BotFactory, -29.9, 26.6},
	} {
		spawn(t, w, s.def, 1, at(w, base, s.x, s.y))
	}
	return w, base, c
}

// A builder at the edge of build range that separation pushes a little way
// out (here: out of the structures it overlaps) keeps building from where it
// ends up. Before T17 it walked back in, popped the approach move the moment
// it was in range, was pushed out again, and repeated forever: a 2–5 tick
// cycle, flagged as a stuck commander in ~12 of 200 sweep games, building
// only part of the time.
func TestBuilderAtRangeEdgeKeepsBuilding(t *testing.T) {
	w, c, site := pocketScene(t)
	moves := 0
	const ticks = 30 * TickRate
	for range ticks {
		w.Step(nil)
		if len(c.Orders) > 0 && c.Orders[0].Kind == OrderMove {
			moves++
		}
		if site.Built >= 1 {
			break
		}
	}
	if moves > TickRate {
		t.Fatalf("builder spent %d of %d ticks on approach moves (orders %+v, %.1f from the site)",
			moves, ticks, c.Orders, surfaceDist(w.Bodies[0], c.Pos, site.Pos))
	}
	if len(c.Orders) == 0 || c.Orders[0].Kind != OrderBuild {
		if site.Built < 1 {
			t.Fatalf("builder dropped its build order at %.3f (orders %+v)", site.Built, c.Orders)
		}
	}
	// Full rate: the launcher costs 350 metal at build rate 20, but resources
	// throttle it, so compare against the time spent in range instead.
	if site.Built < 0.05 {
		t.Fatalf("launcher only %.3f built after %d ticks", site.Built, ticks)
	}
}

// A builder that stops making progress on its approach, out of hold range
// (here pinned in place every tick, standing in for something it can't get
// past), ends the approach after approachGiveUp ticks; the re-approach rule
// then drops the order as unreachable. Before T17 it pressed on forever: only
// terrain ended a move early. The sweep needs this rarely (once in 200
// games), since structures yield to a unit that keeps pushing.
func TestPinnedBuilderDropsOrder(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	build(w, c, defs.EnergyPlant, at(w, base, 120, 0), false)
	if len(c.Orders) == 0 || c.Orders[0].Kind != OrderMove {
		t.Fatalf("test setup: want an approach move, got %+v", c.Orders)
	}
	done := false
	for range 30 * TickRate {
		moveTo(w, c, base)
		w.Step(nil)
		if len(c.Orders) == 0 {
			done = true
			break
		}
	}
	if !done {
		t.Fatalf("pinned builder still has orders %+v", c.Orders)
	}
	if len(structuresOf(w, defs.EnergyPlant)) != 0 {
		t.Fatal("plant placed out of range")
	}
}

func TestHashCoversHoldRange(t *testing.T) {
	w, c, _ := pocketScene(t)
	if !c.build.worked {
		t.Fatal("test setup: builder never reached range")
	}
	before := w.Hash()
	c.build.worked = false
	if w.Hash() == before {
		t.Fatal("Hash ignores the hold-range state")
	}
}

func TestPocketSceneDeterminism(t *testing.T) {
	run := func() uint64 {
		w, _, _ := pocketScene(t)
		for range 20 * TickRate {
			w.Step(nil)
		}
		return w.Hash()
	}
	if a, b := run(), run(); a != b {
		t.Fatalf("pocket scene diverged: %x vs %x", a, b)
	}
}
