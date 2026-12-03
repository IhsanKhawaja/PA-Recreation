package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// metalSnap is sc.snap with the AI's metal storage at frac of a 1000
// capacity, demand over income (factories building), plenty of energy.
func metalSnap(sc *scene, tick uint64, frac float64) protocol.Snapshot {
	s := sc.snap(tick)
	s.Players[1].Metal = protocol.Resource{Income: 10, Demand: 20, Stored: 1000 * frac, Capacity: 1000}
	s.Players[1].Energy = protocol.Resource{Income: 100, Stored: 5000, Capacity: 5000}
	return s
}

// T19: while the counter-launcher is under construction against enemy
// satellites and metal runs short, the idle factories queue nothing, so the
// launcher gets the metal. Production resumes once storage has refilled past
// holdHigh (not just past holdLow: no flapping) or the launcher is finished.
// Without an orbital threat an unfinished launcher is not urgent.
func TestAIHoldsProductionForCounterLauncher(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 5, defs.EnergyPlant, sc.at(700, 0), 0)
	sc.add(2, 6, defs.BotFactory, sc.at(60, 1), 0)
	sc.add(2, 7, defs.VehicleFactory, sc.at(60, 2), 0)
	sc.add(2, 8, defs.BotFabricator, sc.at(30, 1), 1) // busy: no fabricator wanted first
	sc.add(2, 9, defs.VehicleFabricator, sc.at(30, 2), 1)
	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	sc.unit(130).Built = 0.3

	// No threat yet: an unfinished launcher is just another build.
	if got := queued(p.Think(metalSnap(sc, 0, 0))); len(got) != 2 {
		t.Fatalf("no orbital threat, storage empty: want both factories to queue, got %v", got)
	}
	if p.hold {
		t.Fatal("no orbital threat: production held")
	}

	sc.addOrbital(1, 50, defs.OrbitalLaser, sc.at(900, 2), 1)
	if got := queued(p.Think(metalSnap(sc, 20, 0.6))); len(got) != 2 {
		t.Fatalf("threat, but metal in storage: want both factories to queue, got %v", got)
	}
	if got := queued(p.Think(metalSnap(sc, 40, 0.05))); len(got) != 0 {
		t.Fatalf("counter-launcher unfinished, storage empty: want nothing queued, got %v", got)
	}
	if got := queued(p.Think(metalSnap(sc, 60, 0.3))); len(got) != 0 {
		t.Fatalf("storage refilling (30%%, under holdHigh): want still nothing queued, got %v", got)
	}
	if got := queued(p.Think(metalSnap(sc, 80, holdHigh+0.05))); len(got) != 2 {
		t.Fatalf("storage refilled past holdHigh: want both factories to queue, got %v", got)
	}
	if got := queued(p.Think(metalSnap(sc, 100, 0))); len(got) != 0 {
		t.Fatalf("storage empty again: want nothing queued, got %v", got)
	}
	// The launcher finishes: its fighter (the counter) comes first and is
	// urgent too; the land factories still wait while metal is short.
	sc.unit(130).Built = 1
	got := queued(p.Think(metalSnap(sc, 120, 0)))
	if !slices.Equal(got, []protocol.DefID{defs.OrbitalFighter}) {
		t.Fatalf("launcher done, counter fighter wanted: want only the fighter queued, got %v", got)
	}
	sc.unit(130).Queue = []protocol.DefID{defs.OrbitalFighter}
	sc.addOrbital(2, 11, defs.OrbitalFighter, sc.at(40, 0), 0) // ... and enough of them
	sc.unit(130).Queue = nil
	if got := queued(p.Think(metalSnap(sc, 140, 0))); len(got) != 2 {
		t.Fatalf("counter done: want the land factories to queue again, got %v", got)
	}
}

// A launcher site the AI has ordered but not started yet is the urgent build
// too: storage fills up while the builder walks there.
func TestAIHoldsProductionForReservedLauncher(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 5, defs.EnergyPlant, sc.at(700, 0), 0)
	sc.add(2, 6, defs.BotFactory, sc.at(60, 1), 0)
	sc.add(2, 8, defs.BotFabricator, sc.at(30, 1), 1)
	sc.add(2, 9, defs.MetalExtractor, sc.at(700, 3), 0) // past the opening extractors
	sc.add(2, 10, defs.MetalExtractor, sc.at(700, 4), 0)
	sc.addOrbital(1, 50, defs.OrbitalLaser, sc.at(900, 2), 1)
	cmds := p.Think(metalSnap(sc, 0, 0))
	if b := builds(cmds); len(b) != 1 || b[0].Def != launcher {
		t.Fatalf("enemy laser: want the commander to order the counter-launcher, got %+v", b)
	}
	if got := queued(cmds); len(got) != 0 {
		t.Fatalf("counter-launcher ordered, storage empty: want nothing queued, got %v", got)
	}
}
