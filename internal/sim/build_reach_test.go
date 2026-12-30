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
	moves, steps, grew := 0, 0, 0
	const ticks = 30 * TickRate
	for range ticks {
		before := site.Built
		w.Step(nil)
		steps++
		if site.Built > before {
			grew++
		}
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
	// The build rate itself depends on the economy (the launcher drains
	// storage and then throttles), so check the builder worked every tick
	// instead: the launcher grew on all but at most one second of ticks.
	// Before T17 it grew only on the in-range ticks of the cycle.
	if grew < steps-TickRate {
		t.Fatalf("launcher grew on only %d of %d ticks (%.3f built)", grew, steps, site.Built)
	}
}

// Stopping a builder clears its hold-range claim: re-issuing the same build
// from just outside reach (but inside hold range) walks back into reach
// first, like any new order. Before the fix CmdStop left the claim set, so
// the builder resumed from up to its own radius further out (T17 review).
func TestStopClearsHoldRange(t *testing.T) {
	w, base := combatWorld()
	c := spawn(t, w, defs.Commander, 1, base)
	siteDir := at(w, base, 30, 0)
	build(w, c, defs.EnergyPlant, siteDir, false)
	ps := structuresOf(w, defs.EnergyPlant)
	if len(ps) != 1 || !c.build.worked {
		t.Fatalf("test setup: want the plant started from reach (plants %d, worked %v)", len(ps), c.build.worked)
	}
	p := ps[0]
	stepUntil(w, TickRate, func() bool { return false })
	w.Step([]protocol.Command{{Player: c.Owner, Kind: protocol.CmdStop, Units: []protocol.EntityID{c.ID}}})
	if p.Built >= 1 || len(c.Orders) != 0 {
		t.Fatalf("test setup: want a stopped builder and an unfinished plant (built %.3f, orders %+v)", p.Built, c.Orders)
	}
	reach := c.Def.BuildRange + p.Def.Radius
	moveTo(w, c, at(w, base, float64(30-reach-c.Def.Radius/2), 0))
	if w.inBuildRange(c, p.Def, p.Pos) || !w.inHoldRange(c, p.Def, p.Pos) {
		t.Fatalf("test setup: want the builder between reach and hold range (%.1f from the plant, reach %.0f)",
			surfaceDist(w.Bodies[0], c.Pos, p.Pos), reach)
	}
	build(w, c, defs.EnergyPlant, siteDir, false)
	if len(c.Orders) == 0 || c.Orders[0].Kind != OrderMove {
		t.Fatalf("re-issued build skipped the approach from outside reach (orders %+v)", c.Orders)
	}
	if !stepUntil(w, 30*TickRate, func() bool { return p.Built >= 1 }) {
		t.Fatalf("plant not finished after the re-issued build: %.3f (orders %+v)", p.Built, c.Orders)
	}
}

// A builder that stops making progress on its approach, out of hold range
// (here pinned in place every tick, standing in for something it can't get
// past), ends the approach after approachGiveUp ticks; the re-approach rule
// then drops the order as unreachable. Before T17 it pressed on forever: only
// terrain ended a move early. The sweep needed this rarely (once in 200
// games) while structures yielded to a unit that kept pushing (fixed in T18).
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

// A builder whose way ends beside one of its own structures walks on until it is in
// reach. It used to stop there, as units do beside a crowd at the place they are sent
// to, a few steps short, and dropped the order without a word: in a practice match a
// commander between its first extractors, twice in a row.
func TestBuilderPassesOwnStructureToSite(t *testing.T) {
	for _, def := range []protocol.DefID{defs.Commander, defs.BotFabricator, defs.VehicleFabricator} {
		for x := 24.0; x <= 48; x += 4 {
			for y := -8.0; y <= 8; y += 4 {
				w, base := combatWorld()
				c := spawn(t, w, def, 1, base)
				spawn(t, w, defs.EnergyPlant, 1, at(w, base, x, y))
				build(w, c, defs.VehicleFactory, at(w, base, 100, 0), false)
				for range 20 * TickRate {
					if w.Step(nil); len(structuresOf(w, defs.VehicleFactory)) > 0 {
						break
					}
				}
				if len(structuresOf(w, defs.VehicleFactory)) == 0 {
					t.Errorf("%s with a plant at %v, %v: nothing built, %.0f from the site, orders %v", def, x, y, surfaceDist(w.Bodies[0], c.Pos, at(w, base, 100, 0)), c.Orders)
				}
			}
		}
	}
}
