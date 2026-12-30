package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// breakScene is gateScene late in a match, with an advanced fabricator at home and
// the enemy commander and his base on the moon.
func breakScene(t *testing.T) (sc *scene, p *Player, moon protocol.TerrainData, think func(tick uint64) []protocol.Command, fab protocol.EntityID) {
	sc, p, moon, spot, on := gateScene(t)
	sc.remove(1)
	on(1, 1, defs.Commander, spot(0).Scale(-1))
	on(1, 300, defs.BotFactory, sc.at(30, 1).Norm().Scale(-moon.Radius))
	fab = 230
	sc.add(2, fab, defs.AdvBotFabricator, sc.at(40, 1), 0)
	think = func(tick uint64) []protocol.Command {
		established(sc, tick)
		s := sc.rich(tick, 2*breakIncome)
		s.Bodies = []protocol.BodyState{{ID: sc.td.Body}, {ID: sim.MoonID}}
		return p.Think(s)
	}
	return sc, p, moon, think, fab
}

// Late in the match, with the enemy commander on the moon and none at home, the AI puts up
// a unit cannon and throws a crew to the far side, who build the titan there.
func TestAIBreaksAPlanet(t *testing.T) {
	sc, p, moon, think, fab := breakScene(t)
	cannons := func(tick uint64) int { return len(ofKind(think(tick), protocol.CmdBuild, defs.UnitCannon)) }
	if cannons(20) != 0 {
		t.Fatal("a unit cannon in the opening")
	}
	if cannons(breakAfter) != 1 {
		t.Fatalf("want a unit cannon, %d does %+v", fab, orderOf(think(breakAfter), fab))
	}
	sc.add(2, 235, defs.UnitCannon, sc.at(150, 3), 0)
	cmds := think(breakAfter + 20)
	if a, b := ofKind(cmds, protocol.CmdQueueUnit, defs.BotAssault), ofKind(cmds, protocol.CmdQueueUnit, defs.AdvBotFabricator); len(a) != 1 || a[0].Count != breakGuard || len(b) != 1 || b[0].Count != breakCrew {
		t.Fatalf("want it loaded, got %+v and %+v", a, b)
	}
	rally := func(tick uint64) []protocol.Command { return ofKind(think(tick), protocol.CmdSetRally, "") }
	sc.unit(235).Held = breakGuard
	if got := rally(breakAfter + 40); len(got) != 0 {
		t.Fatalf("throws before all are aboard: %+v", got)
	}
	sc.unit(235).Held = breakGuard + breakCrew
	got := rally(breakAfter + 60)
	if len(got) != 1 || got[0].Body != sim.MoonID {
		t.Fatalf("want them thrown to the moon, got %+v", got)
	}
	if d := dist(got[0].Pos, sc.unit(1).Pos); d < moon.Radius {
		t.Errorf("they land %.0f from the enemy commander", d)
	}
	sc.unit(235).Rally, sc.unit(235).Held = got[0].Pos, 0
	if got := rally(breakAfter + 80); len(got) != 1 || got[0].Pos.Len() != 0 {
		t.Errorf("want its rally point cleared, got %+v", got)
	}
	u := sc.unit(fab)
	u.Body, u.Pos = sim.MoonID, sc.unit(235).Rally
	sc.unit(235).Rally = u.Pos.Scale(0)
	gate := ofKind(think(breakAfter+90), protocol.CmdBuild, defs.Teleporter)
	if len(gate) != 1 || gate[0].Body != sim.MoonID {
		t.Fatalf("want a way for the army first, got %+v", gate)
	}
	sc.add(2, 236, defs.Teleporter, gate[0].Pos.Norm().Scale(moon.Radius), 0)
	sc.unit(236).Body = sim.MoonID
	cmds = think(breakAfter + 100)
	site := ofKind(cmds, protocol.CmdBuild, defs.PlanetBreaker)
	if len(site) != 1 || site[0].Body != sim.MoonID || site[0].Units[0] != fab {
		t.Fatalf("want the titan built by %d on the moon, got %+v", fab, orderOf(cmds, fab))
	}
	cmds = think(breakAfter + 120)
	if got := ofKind(cmds, protocol.CmdBuild, defs.PlanetBreaker); len(got) != 0 {
		t.Errorf("a second one: %+v", got)
	}
	if got := ofKind(cmds, protocol.CmdQueueUnit, defs.AdvBotFabricator); len(got) != 0 && slices.Contains(got[0].Units, 235) {
		t.Errorf("another crew: %+v", got)
	}
	sc.add(2, 240, defs.PlanetBreaker, site[0].Pos, 0)
	sc.unit(240).Body, sc.unit(240).Built = sim.MoonID, 0.1
	sc.add(2, 231, defs.BotFabricator, u.Pos, 0)
	sc.unit(231).Body = sim.MoonID
	cmds = think(breakAfter + 140)
	for _, id := range []protocol.EntityID{fab, 231} {
		if c := orderOf(cmds, id); c.Kind != protocol.CmdAssist || c.Target != 240 {
			t.Errorf("%d doesn't help with it: %+v", id, c)
		}
	}
	// Once nothing can stop it the moon is as good as gone.
	s := sc.rich(breakAfter+160, breakIncome)
	s.Bodies = []protocol.BodyState{{ID: sc.td.Body}, {ID: sim.MoonID, Ends: breakAfter + 170}}
	for _, c := range p.Think(s) {
		if c.Body == sim.MoonID {
			t.Errorf("still sends somebody there: %+v", c)
		}
	}
	if len(p.others) != 0 {
		t.Error("still knows the moon")
	}
}

// No titan where a friend is, nor while there is an enemy commander to walk to.
func TestAISparesAPlanet(t *testing.T) {
	sc, p, _, think, _ := breakScene(t)
	sc.add(1, 3, defs.Commander, sc.base.Scale(-sc.td.Radius), 0)
	if think(breakAfter); p.doomed() != nil {
		t.Error("the moon is doomed with an enemy commander at home")
	}
	sc, p, moon, _, _ := breakScene(t)
	sc.add(3, 4, defs.Commander, moon.Cells[0].Scale(moon.Radius), 0)
	sc.unit(4).Body = sim.MoonID
	established(sc, breakAfter)
	s := sc.rich(breakAfter, 2*breakIncome)
	s.Players[0].Team, s.Players[1].Team = 1, 2
	s.Players = append(s.Players, protocol.PlayerState{ID: 3, Alive: true, Team: 2})
	if p.Think(s); p.doomed() != nil {
		t.Error("would break a friend's planet apart")
	}
}

// Against an enemy's titan the army goes at once, however few they are, and bombs and
// satellites take it first.
func TestAIStopsAPlanetBreaker(t *testing.T) {
	sc := newScene(t)
	p := New(2, sc.td)
	var tanks []protocol.EntityID
	for i := range 3 {
		tanks = append(tanks, protocol.EntityID(50+i))
		sc.add(2, tanks[i], defs.VehicleTank, sc.at(30, float64(i)), 0)
	}
	p.Think(sc.snap(20))
	var spot protocol.UnitState
	for d := 300.0; d < 700; d += 20 { // somewhere to walk to
		if at := sc.at(d, 1); p.onFoot(at) {
			sc.add(1, 400, defs.PlanetBreaker, at, 0)
			spot = *sc.unit(400)
			break
		}
	}
	if spot.ID == 0 {
		t.Fatal("nowhere to put it")
	}
	sc.unit(400).Built = 0.3
	var sent []protocol.EntityID
	for _, c := range army(p.Think(sc.snap(40))) {
		sent = append(sent, c.Units...)
	}
	slices.Sort(sent)
	if !slices.Equal(sent, tanks) {
		t.Fatalf("sent %v, want %v", sent, tanks)
	}
	if goal := p.active[0].goal; dist(goal, spot.Pos) > 1 {
		t.Errorf("they go %.0f from it", dist(goal, spot.Pos))
	}
	if c := p.strikeCandidates(&soldier{pos: sc.at(0, 0)}); len(c) == 0 || c[0].id != 400 {
		t.Errorf("satellites go for %+v first", c)
	}
}

// With no enemy left to fight at home, half the army goes to the planet where he still is,
// though only one turret is known there; with his commander at home as few as that takes.
func TestAICrossesInForce(t *testing.T) {
	for _, away := range []bool{true, false} {
		sc, p, moon, spot, on := gateScene(t)
		on(2, 220, defs.Teleporter, moon.Cells[moon.Neighbors[p.others[0].loc.Nearest(spot(1).Norm())][1]].Scale(moon.Radius))
		sc.add(2, 221, defs.Teleporter, sc.at(150, 3), 0)
		on(1, 300, defs.DefenseTurret, spot(6))
		if away {
			sc.remove(1)
			p.guessed = true // it has looked for him at his start
		}
		for i := range 60 {
			sc.add(2, protocol.EntityID(400+i), defs.VehicleTank, sc.at(40+float64(i%6)*8, float64(i)), 0)
		}
		sent := 0
		for _, c := range p.Think(rich(sc, reaimEvery)) {
			if c.Kind == protocol.CmdAttackMove && c.Body == sim.MoonID {
				sent += len(c.Units)
			}
		}
		if away && sent < 30 || !away && (sent < sortieMin || sent >= 30) {
			t.Errorf("commander away %v: sent %d of 60", away, sent)
		}
	}
}
