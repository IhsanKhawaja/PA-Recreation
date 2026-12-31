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
	s.Players[1].Energy = protocol.Resource{Income: 2000, Stored: 5000, Capacity: 5000}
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
	for i := range guardsPerSat { // ... and enough of them
		sc.addOrbital(2, protocol.EntityID(11+i), defs.OrbitalFighter, sc.at(40+10*float64(i), 0), 0)
	}
	sc.unit(130).Queue = nil
	if got := queued(p.Think(metalSnap(sc, 140, 0))); len(got) != 2 {
		t.Fatalf("counter done: want the land factories to queue again, got %v", got)
	}
}

// strikeOrders returns, per unit, the target of the CmdAttack orders in cmds.
func strikeOrders(cmds []protocol.Command) map[protocol.EntityID]protocol.EntityID {
	out := map[protocol.EntityID]protocol.EntityID{}
	for _, c := range cmds {
		if c.Kind == protocol.CmdAttack {
			for _, id := range c.Units {
				out[id] = c.Target
			}
		}
	}
	return out
}

// T19: satellites spread over the enemy structures that qualify as targets
// instead of all shooting the one closest to them, and focus fire only when
// a single target is left. A satellite on a target keeps it (no re-order);
// a new target draws off one of the satellites doubled up on the same one.
func TestAISatellitesSpreadTargets(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.unit(1).Pos = sc.at(1200, 0) // enemy commander, not antipodal
	sats := []protocol.EntityID{10, 11, 12}
	for i, id := range sats {
		sc.addOrbital(2, id, defs.OrbitalLaser, sc.at(40, 0.2*float64(i)), 0)
	}
	sc.add(1, 61, defs.DefenseTurret, sc.at(1150, 0.1), 0) // all three near the commander
	sc.add(1, 62, defs.DefenseTurret, sc.at(1140, -0.1), 0)
	sc.add(1, 63, defs.BotFactory, sc.at(1100, 0.05), 0)
	aim := map[protocol.EntityID]protocol.EntityID{}
	think := func(tick uint64) map[protocol.EntityID]protocol.EntityID {
		got := strikeOrders(p.Think(sc.snap(tick)))
		for id, tgt := range got {
			aim[id] = tgt
			sc.unit(id).Orders = 1
		}
		return got
	}
	think(reaimEvery)
	if len(aim) != 3 || aim[10] == aim[11] || aim[10] == aim[12] || aim[11] == aim[12] {
		t.Fatalf("3 satellites, 3 targets: want distinct targets, got %v", aim)
	}
	if got := think(2 * reaimEvery); len(got) != 0 {
		t.Fatalf("satellites on their targets were re-ordered: %v", got)
	}
	// Two targets die: everyone focuses the last one; its shooter isn't re-ordered.
	var keeper protocol.EntityID
	for _, id := range sats {
		if aim[id] == 61 {
			keeper = id
		} else {
			sc.remove(aim[id])
			sc.unit(id).Orders = 0 // the sim drops an attack on a dead target
		}
	}
	got := think(3 * reaimEvery)
	if _, ok := got[keeper]; ok || len(got) != 2 {
		t.Fatalf("one target left: want the other two sent at it and %d left alone, got %v", keeper, got)
	}
	for _, id := range sats {
		if aim[id] != 61 {
			t.Fatalf("one target left: want all on 61, got %v", aim)
		}
	}
	// A new target: one of the doubled-up satellites switches (the lowest ID
	// keeps 61), the third stays where it is.
	sc.add(1, 64, defs.DefenseTurret, sc.at(1160, -0.05), 0)
	got = think(4 * reaimEvery)
	if len(got) != 1 || got[10] != 0 {
		t.Fatalf("new target: want exactly one satellite (not 10) re-ordered to it, got %v", got)
	}
	for _, tgt := range got {
		if tgt != 64 {
			t.Fatalf("new target: want the switch to 64, got %v", got)
		}
	}
}

// T19: once its launcher is up (and the economy established), the AI builds
// an orbital fighter after each of its first satellites, up to maxEscorts,
// so the satellites have escorts even when the enemy has no orbital units:
// laser, fighter, laser, fighter, laser. Not without the economy.
func TestAIBuildsEscortFighters(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	next := func(tick uint64) []protocol.DefID {
		t.Helper()
		var got []protocol.DefID
		for _, c := range p.Think(established(sc, tick)) {
			if c.Kind == protocol.CmdQueueUnit && slices.Equal(c.Units, []protocol.EntityID{130}) {
				got = append(got, c.Def)
			}
		}
		return got
	}
	want := []protocol.DefID{defs.OrbitalLaser, defs.OrbitalFighter, defs.OrbitalLaser, defs.OrbitalFighter, defs.OrbitalLaser}
	for i, def := range want {
		tick := uint64(20 * i)
		if got := next(tick); !slices.Equal(got, []protocol.DefID{def}) {
			t.Fatalf("item %d: want %s queued, got %v", i, def, got)
		}
		sc.addOrbital(2, protocol.EntityID(140+i), def, sc.at(50, float64(i)), 1) // finished
	}
	if got := next(200); len(got) != 0 {
		t.Fatalf("%d lasers and %d escorts: want nothing more, got %v", maxStrike, maxEscorts, got)
	}
	// Without the economy: a satellite but no escort.
	sc.remove(141)
	sc.remove(143)
	if got := queued(p.Think(incomeSnap(sc, 220, orbitIncome/2))); len(got) != 0 {
		t.Fatalf("weak economy: want no escort, got %v", got)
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
	sc.add(2, 131, defs.OrbitTurret, sc.at(60, 3), 0) // skylance.go: that comes first
	sc.addOrbital(1, 50, defs.OrbitalLaser, sc.at(900, 2), 1)
	cmds := p.Think(metalSnap(sc, 0, 0))
	if b := builds(cmds); len(b) != 1 || b[0].Def != launcher {
		t.Fatalf("enemy laser: want the commander to order the counter-launcher, got %+v", b)
	}
	if got := queued(cmds); len(got) != 0 {
		t.Fatalf("counter-launcher ordered, storage empty: want nothing queued, got %v", got)
	}
}
