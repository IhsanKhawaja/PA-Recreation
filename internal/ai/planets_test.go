package ai

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// apartWorld is a match for players in a system of several planets that all can be started on.
func apartWorld(t *testing.T, seed uint64, players int, landing bool, on ...protocol.BodyID) *sim.World {
	t.Helper()
	s := planetspec.Generate(seed, 3, 0, players)
	for n := 2; n <= s.Bodies(); n++ {
		s.SetStart(n, true)
	}
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Players, cfg.Landing, cfg.Planet, cfg.Moons, cfg.StartOn = seed, players, landing, &s.Home, s.All(), on
	return sim.New(cfg)
}

func computers(w *sim.World, from protocol.PlayerID, policy LandPolicy) (out []*Player) {
	home, _ := w.Terrain(1)
	for _, p := range w.Players[from-1:] {
		out = append(out, New(p.ID, home).Landing(uint8(policy)))
	}
	return out
}

// A computer that starts on another planet lives there: it builds its base around itself, takes
// the metal, and knows that its enemy is somewhere else.
func TestAIStartsOnAnotherPlanet(t *testing.T) {
	w := apartWorld(t, 3, 2, false, 1, 3)
	if on := w.StartBodies(); on[1] != 3 {
		t.Fatalf("starts on %v", on)
	}
	ais := computers(w, 1, LandAnywhere)
	d := NewDriver(w, ais...)
	for range 4 * 1200 {
		d.Step(nil)
	}
	for i, p := range ais {
		if body := w.StartBodies()[i]; p.td.Body != body || !p.alone() {
			t.Errorf("player %d is at home on %d and alone %v, want %d and true", p.id, p.td.Body, p.alone(), body)
		}
		extractors, factories := 0, 0
		for _, u := range w.Units {
			if u.Owner != p.id {
				continue
			}
			if away := u.Body != w.StartBodies()[i] && u.Def.Kind == protocol.DefStructure; away && (u.Body != 2 || !u.Def.NeedsMetalSpot) { // planet 2 is empty: there it may take the metal by now
				t.Errorf("player %d has a %s on planet %d in the opening", p.id, u.Def.ID, u.Body)
			}
			if u.Def.ID == defs.MetalExtractor {
				extractors++
			} else if u.Def.ID == defs.BotFactory || u.Def.ID == defs.VehicleFactory {
				factories++
			}
		}
		if extractors < 5 || factories < 2 {
			t.Errorf("after 4 minutes player %d has %d extractors and %d factories", p.id, extractors, factories)
		}
	}
}

// Where there are several planets the computers wait for the people, and then land as the
// match says.
func TestAIChoosesAPlanet(t *testing.T) {
	for _, c := range []struct {
		policy LandPolicy
		person protocol.BodyID // 0 = never chooses
	}{{LandWith, 3}, {LandWith, 1}, {LandAway, 1}, {LandAway, 3}, {LandWith, 0}, {LandAnywhere, 1}} {
		w := apartWorld(t, 3, 2, true)
		d := NewDriver(w, computers(w, 2, c.policy)...)
		for range 100 {
			d.Step(nil)
		}
		zones := w.Snapshot().Landing.Zones
		if slices.ContainsFunc(zones, func(z protocol.LandingZone) bool { return z.Chosen }) {
			t.Fatal("the computer doesn't wait")
		}
		if c.person > 0 {
			i := slices.IndexFunc(zones, func(z protocol.LandingZone) bool { return z.Player == 1 && z.Body == c.person })
			d.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: c.person, Pos: zones[i].Spot}})
			for range 2*ThinkEvery + sim.LandingCountdown + sim.LandingDrop {
				d.Step(nil)
			}
		} else {
			for range sim.LandingTimeMany + sim.LandingCountdown + sim.LandingDrop {
				d.Step(nil)
			}
		}
		if w.Snapshot().Landing.On {
			t.Fatalf("policy %d, the person on %d: the computer never lands", c.policy, c.person)
		}
		on, people := w.StartBodies(), max(c.person, 1)
		if on[0] != people || c.policy == LandWith && on[1] != people || c.policy == LandAway && on[1] == people {
			t.Errorf("policy %d, the person on %d: they started on %v", c.policy, c.person, on)
		}
	}
}

// Which planet a computer picks by itself depends on the match, those of a team pick the same,
// and an easy one, or one on a person's team, goes where that person is.
func TestPickZone(t *testing.T) {
	zones := []protocol.LandingZone{{Body: 1}, {Body: 2}, {Body: 4}}
	teams := []protocol.PlayerState{{ID: 1, Team: 1}, {ID: 2, Team: 1}, {ID: 3, Team: 2}, {ID: 4, Team: 2}}
	td := newScene(t).td
	seen := map[protocol.BodyID]bool{}
	for i := range 40 {
		zones[0].Center = mathx.V3(float64(i)+0.5, 0, 0)
		pick := func(id protocol.PlayerID, people ...person) protocol.BodyID {
			return zones[New(id, td).pickZone(zones, people, teams)].Body
		}
		if a, b := pick(3), pick(4); a != b {
			t.Fatalf("those of one team pick %d and %d", a, b)
		}
		seen[pick(3)] = true
		if on := pick(2, person{1, 4}); on != 4 {
			t.Fatalf("on a person's team, who is on 4, it picks %d", on)
		}
		if on := zones[New(3, td).At([]uint8{0, 0, uint8(Easy)}).pickZone(zones, []person{{1, 2}}, teams)].Body; on != 2 {
			t.Fatalf("an easy one picks %d, the person is on 2", on)
		}
	}
	if len(seen) != len(zones) {
		t.Errorf("in 40 matches it picked only %v", seen)
	}
}

// With its enemy on the moon an AI has a launcher early, keeps its army at home, sends a
// party of landers at once, and builds the teleporter there before anything else.
func TestAIInvades(t *testing.T) {
	sc, p, moon, spot, on := gateScene(t)
	sc.remove(1)
	on(1, 1, defs.Commander, spot(0).Scale(-1))
	for i := range 40 {
		sc.add(2, protocol.EntityID(400+i), defs.VehicleTank, sc.at(80, float64(i)), 0)
	}
	bodies := []protocol.BodyState{{ID: sc.td.Body}, {ID: sim.MoonID}}
	think := func(tick uint64) []protocol.Command {
		s := established(sc, tick)
		s.Bodies = bodies
		return p.Think(s)
	}
	think(20)
	if !p.alone() || p.invades() == nil {
		t.Fatalf("alone %v, army %.0f, invades %v", p.alone(), p.armyMetal(), p.invades())
	}
	if len(ofKind(think(40), protocol.CmdAttackMove, "")) != 0 {
		t.Error("its army marches, with nobody to fight on this planet")
	}
	sc.add(2, 300, defs.Teleporter, sc.at(200, 1), 0)
	for i := range partySize - 1 {
		sc.addOrbital(2, protocol.EntityID(310+i), defs.OrbitalLander, sc.at(100, float64(i)), 0)
	}
	if got := ofKind(think(60), protocol.CmdTransfer, ""); len(got) != 0 {
		t.Fatalf("a party of %d leaves", partySize-1)
	}
	sc.addOrbital(2, 320, defs.OrbitalLander, sc.at(100, 4), 0)
	got := ofKind(think(80), protocol.CmdTransfer, "")
	if len(got) != 1 || got[0].Body != sim.MoonID || len(got[0].Units) != partySize {
		t.Fatalf("want %d landers sent to the moon together, got %+v", partySize, got)
	}
	king := sc.unit(1).Pos
	if d := got[0].Pos.Norm().AngleTo(king.Norm()) * moon.Radius; d < moon.Radius {
		t.Errorf("they come down %.0f from the enemy commander", d)
	}
	for i := range partySize - 1 {
		sc.remove(protocol.EntityID(310 + i))
	}
	sc.remove(320)
	on(2, 330, defs.VehicleFabricator, got[0].Pos)
	on(2, 331, defs.VehicleFabricator, got[0].Pos)
	gate := ofKind(think(100), protocol.CmdBuild, defs.Teleporter)
	gate = slices.DeleteFunc(gate, func(c protocol.Command) bool { return c.Body != sim.MoonID })
	if len(gate) != 1 || len(gate[0].Units) != 2 {
		t.Errorf("want both at work on the teleporter there, got %+v", gate)
	}
}

// Without missiles an AI gathers satellites and sends them all together at the commander on
// the moon, where they shoot at him once they see him.
func TestAISendsSatellites(t *testing.T) {
	sc, p, moon, spot, on := gateScene(t)
	p.Without([]protocol.DefID{defs.NukeLauncher})
	sc.remove(1)
	king := spot(0).Scale(-1)
	on(1, 1, defs.Commander, king)
	sat := func(i int) protocol.EntityID { return protocol.EntityID(500 + i) }
	think := func(tick uint64) []protocol.Command {
		s := established(sc, tick)
		s.Bodies = []protocol.BodyState{{ID: sc.td.Body}, {ID: sim.MoonID}}
		return ofKind(p.Think(s), protocol.CmdTransfer, "")
	}
	for i := range raidFirst - 1 {
		sc.addOrbital(2, sat(i), defs.OrbitalLaser, sc.at(100, float64(i)), 0)
	}
	if got := think(siloAfter); len(got) != 0 {
		t.Fatalf("%d leave alone: %+v", raidFirst-1, got)
	}
	sc.addOrbital(2, sat(9), defs.OrbitalLaser, sc.at(100, 4), 0)
	got := think(siloAfter + 20)
	if len(got) != 1 || len(got[0].Units) != raidFirst || got[0].Body != sim.MoonID || got[0].Pos.Norm().AngleTo(king.Norm())*moon.Radius > 50 {
		t.Fatalf("want %d sent to the commander at %v, got %+v", raidFirst, king, got)
	}
	if p.raidSize() <= raidFirst {
		t.Error("the next time no more go")
	}
	for _, id := range got[0].Units {
		u := sc.unit(id)
		u.Body, u.Pos = sim.MoonID, king.Scale(1.3)
	}
	s := established(sc, siloAfter+2000)
	s.Bodies = []protocol.BodyState{{ID: sc.td.Body}, {ID: sim.MoonID}}
	if at := ofKind(p.Think(s), protocol.CmdAttack, ""); len(at) != 1 || at[0].Target != 1 || len(at[0].Units) != raidFirst {
		t.Errorf("over him they do %+v", at)
	}
}
