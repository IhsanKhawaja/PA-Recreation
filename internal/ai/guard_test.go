package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// An enemy launcher in sight, or only remembered, is enough to want a guard:
// a launcher first, then a fighter, and no more while nothing flies.
func TestAIGuardsOnceItFindsALauncher(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	sc.add(2, 6, defs.BotFactory, sc.at(60, 1), 0)
	sc.add(2, 7, defs.VehicleFactory, sc.at(60, 2), 0)
	sc.add(2, 130, launcher, sc.at(60, 0), 0)
	ghosts := func(s protocol.Snapshot, owner protocol.PlayerID) protocol.Snapshot {
		s.Ghosts = []protocol.GhostState{{ID: 99, Def: launcher, Owner: owner, Body: sc.td.Body, Pos: sc.at(900, 3), Built: 1}}
		return s
	}
	if got := queued(p.Think(sc.snap(0))); slices.Contains(got, defs.OrbitalFighter) {
		t.Fatalf("nothing seen: queued %v", got)
	}
	if got := queued(p.Think(ghosts(sc.snap(20), 1))); !slices.Contains(got, defs.OrbitalFighter) {
		t.Fatalf("an enemy launcher is remembered: want a fighter queued, got %v", got)
	}
	out := ghosts(sc.snap(40), 1)
	out.Players[0].Alive = false
	if got := queued(p.Think(out)); slices.Contains(got, defs.OrbitalFighter) {
		t.Fatalf("its owner is out of the game: queued %v", got)
	}
	sc.addOrbital(2, 11, defs.OrbitalFighter, sc.at(40, 0), 0)
	if got := queued(p.Think(ghosts(sc.snap(60), 1))); slices.Contains(got, defs.OrbitalFighter) {
		t.Fatalf("a guard is up: queued another, %v", got)
	}
	// Without a launcher of its own it wants to build one, though its
	// economy isn't there yet.
	sc.remove(130)
	sc.remove(11)
	p.Think(ghosts(sc.snap(80), 1))
	if !p.wantGuard() {
		t.Error("no launcher, no fighter: want a guard")
	}
}

// Guards stay at the base: two per satellite seen, for as long as satellites
// are remembered. They don't escort, they leave a satellite far away to other
// fighters, and they come back after a chase.
func TestAIGuardsStayHome(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	for i := range 3 {
		sc.addOrbital(2, protocol.EntityID(10+i), defs.OrbitalFighter, sc.at(20+20*float64(i), 0), 0)
	}
	sc.addOrbital(2, 20, defs.OrbitalLaser, sc.at(800, 1), 1) // its own satellite, out on an attack
	sc.addOrbital(1, 50, defs.OrbitalLaser, sc.at(1200, 2), 1)
	orders := func(tick uint64) map[protocol.EntityID]protocol.Command {
		out := map[protocol.EntityID]protocol.Command{}
		for _, c := range p.Think(sc.snap(tick)) {
			if c.Kind != protocol.CmdAttackMove && c.Kind != protocol.CmdMove {
				continue
			}
			for _, id := range c.Units {
				out[id] = c
				if u := sc.unit(id); u != nil {
					u.Orders = 1
				}
			}
		}
		return out
	}
	got := orders(0)
	if _, ok := got[12]; !ok || len(got) != 1 {
		t.Fatalf("a satellite far away: want only the third fighter to hunt it, got %+v", got)
	}
	// Over the base it is everyone's.
	sc.unit(50).Pos = sc.at(200, 2).Norm().Scale(sc.unit(50).Pos.Len())
	got = orders(reaimEvery)
	for id := protocol.EntityID(10); id <= 12; id++ {
		if _, ok := got[id]; !ok {
			t.Fatalf("a satellite at the base: want all three to answer it, got %+v", got)
		}
	}
	// It is gone and the chase took them far: the guards come home, the
	// third escorts.
	sc.remove(50)
	for id := protocol.EntityID(10); id <= 12; id++ {
		sc.unit(id).Pos = sc.at(700, 2).Norm().Scale(sc.unit(id).Pos.Len())
		sc.unit(id).Orders = 0
	}
	got = orders(2 * reaimEvery)
	for id := protocol.EntityID(10); id <= 11; id++ {
		if c, ok := got[id]; !ok || c.Kind != protocol.CmdMove || p.fromBase(c.Pos) > homeRadius {
			t.Fatalf("want guard %d sent home, got %+v", id, c)
		}
	}
	if c := got[12]; c.Kind != protocol.CmdAttackMove || dist(c.Pos, sc.unit(20).Pos) > 1 {
		t.Fatalf("want the third fighter to escort the satellite, got %+v", c)
	}
	// Long after the last sighting nobody has to stay.
	p.Think(sc.snap(2*reaimEvery + satMemory))
	if n := p.guardsWanted(); n != 0 {
		t.Errorf("no satellite seen for %d ticks: still want %d guards", satMemory, n)
	}
	// Late in a match nobody has to stay either, or it might never end.
	sc.addOrbital(1, 51, defs.OrbitalLaser, sc.at(1200, 2), 1)
	p.Think(sc.snap(guardsUntil - ThinkEvery))
	if n := p.guardsWanted(); n != guardsPerSat {
		t.Errorf("just before guardsUntil: want %d guards, got %d", guardsPerSat, n)
	}
	p.Think(sc.snap(guardsUntil))
	if n := p.guardsWanted(); n != 0 {
		t.Errorf("after guardsUntil: still want %d guards", n)
	}
}
