package warmatch

import (
	"slices"
	"testing"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/galaxy"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// battles are the battles for some stars of war seed, with techs.
func battles(seed uint64, level int, techs ...string) (out []galaxy.Battle) {
	w := galaxy.Begin(galaxy.Plan{Seed: seed, Level: level, Side: int8(seed % 4), Loadout: "armor"}, nil, time.Unix(0, 0))
	for i := range w.Stars {
		w.Stars[i].Seen = w.Stars[i].Side == galaxy.Nobody
	}
	for i := range w.Stars {
		if b, ok := w.Battle(i); ok {
			b.Techs = techs
			out = append(out, b)
		}
	}
	return out
}

// Every battle of a war can be made, for everybody who can be in it, and begins with a
// commander for each.
func TestEveryBattleBegins(t *testing.T) {
	n := 4
	if testing.Short() {
		n = 1
	}
	for seed := range uint64(n) {
		for i, b := range battles(seed, int(seed+2)%5, "vehicles", galaxy.Ally, galaxy.Ally) {
			if i%3 != 0 {
				continue
			}
			g, d, err := NewBattle(b)
			if err != nil {
				t.Errorf("seed %d, %s: %v", seed, b.Name, err)
				continue
			}
			d.Step(nil)
			for _, p := range g.Players {
				if g.Unit(p.Commander) == nil {
					t.Errorf("seed %d, %s: player %d has no commander", seed, b.Name, p.ID)
				}
			}
			if len(g.Players) != b.Players() || g.Player(1).Team != 1 || g.Player(2).Team != 2 || g.Players[len(g.Players)-1].Team != 1 {
				t.Errorf("seed %d, %s: the teams are wrong", seed, b.Name)
			}
		}
	}
}

// What there is technology for can be built, and nothing else that needs some.
func TestBattleTech(t *testing.T) {
	can := func(techs []string, id protocol.DefID) bool { return !slices.Contains(closedTo(techs), id) }
	always := []protocol.DefID{defs.MetalExtractor, defs.EnergyPlant, defs.DefenseTurret, defs.AATurret, defs.OrbitTurret, defs.Radar, defs.Teleporter, defs.AntiNuke, defs.AdvExtractor}
	for _, id := range always {
		if !can(nil, id) {
			t.Errorf("%s needs technology", id)
		}
	}
	for _, c := range []struct {
		tech string
		ids  []protocol.DefID
	}{
		{"bots", []protocol.DefID{defs.BotFactory}}, {"vehicles2", []protocol.DefID{defs.VehicleFactory, defs.AdvVehicleFactory}},
		{"orbit", []protocol.DefID{defs.OrbitalLauncher}}, {"titans", []protocol.DefID{defs.BotTitanFrame, defs.PlanetBreaker}},
		{"guns", []protocol.DefID{defs.Artillery, defs.AdvArtillery}}, {"silos", []protocol.DefID{defs.NukeLauncher}},
	} {
		for _, id := range c.ids {
			if can(nil, id) || !can([]string{c.tech}, id) {
				t.Errorf("%s doesn't come with %s", id, c.tech)
			}
		}
	}
	for _, tech := range galaxy.Techs { // each does something
		_, better := battleBoosts[tech.ID]
		if other := slices.Contains([]string{galaxy.Bank, galaxy.Ally, "stores", "vanguard"}, tech.ID); tech.Opens != (len(opens[tech.ID]) > 0) || !tech.Opens && !better && !other {
			t.Errorf("%s does nothing", tech.ID)
		}
	}
	for id := range battleBoosts {
		if _, ok := galaxy.TechOf(id); !ok || len(battleBoosts[id].Defs) == 0 {
			t.Errorf("%s is no technology, or of nothing", id)
		}
	}
	// The stats in a battle.
	b := battles(1, 1, "vehicles", "vehicles-armor", "walls", "crash")[0]
	g, _, err := NewBattle(b)
	if err != nil {
		t.Fatal(err)
	}
	mine := map[protocol.DefID]protocol.DefInfo{}
	for _, d := range g.CatalogFor(1) {
		mine[d.ID] = d
	}
	if mine[defs.VehicleTank].MaxHealth != 1.5*defs.Get(defs.VehicleTank).MaxHealth || mine[defs.DefenseTurret].MaxHealth != 2*defs.Get(defs.DefenseTurret).MaxHealth || mine[defs.BotRaider].MaxHealth != defs.Get(defs.BotRaider).MaxHealth {
		t.Error("armor is for the wrong ones")
	}
	if slices.Contains(mine[defs.Commander].Builds, defs.BotFactory) || !slices.Contains(mine[defs.Commander].Builds, defs.VehicleFactory) {
		t.Errorf("the commander builds %v", mine[defs.Commander].Builds)
	}
	// Assault has no towers.
	b.Bare = true
	tech := battleTech(b)[0]
	if !slices.Contains(tech.Locked, defs.DefenseTurret) || !slices.Contains(tech.Locked, defs.AATurret) || slices.Contains(tech.Locked, defs.Wall) {
		t.Errorf("without towers, %v is locked", tech.Locked)
	}
}

// The same battle goes the same way, and what comes with the commander is there.
func TestBattleIsTheSameAgain(t *testing.T) {
	b := battles(2, 1, "vehicles", "vanguard", "stores")[0]
	play := func() (uint64, int, float64) {
		g, d, err := NewBattle(b)
		if err != nil {
			t.Fatal(err)
		}
		metal := 0.0
		for g.Tick() < 2400 {
			d.Step(nil)
			metal = max(metal, g.Player(1).Metal.Stored)
		}
		n := 0
		for _, u := range g.Units {
			if u.Owner == 1 && (u.Def.ID == defs.VehicleTank || u.Def.ID == defs.VehicleFabricator) {
				n++
			}
		}
		return g.Hash(), n, metal
	}
	h, n, metal := play()
	if h2, _, _ := play(); h2 != h {
		t.Error("it goes another way the second time")
	}
	if n != 9 || metal < 9000 {
		t.Errorf("%d units and %v metal came along", n, metal)
	}
}

// The first battle of a war is won by somebody slow, and lost by nobody at all.
func TestFirstBattle(t *testing.T) {
	if testing.Short() {
		t.Skip("plays a whole match")
	}
	b := battles(3, 0, "vehicles", "drills")[0]
	g, d, err := NewBattle(b)
	if err != nil {
		t.Fatal(err)
	}
	s := g.Stand(d, 30, 8)
	over := false
	for g.Tick() < 40*1200 && !over {
		s.Step()
		over, _, _ = g.GameOver()
	}
	if _, winner, tick := g.GameOver(); !over || winner != 1 {
		t.Errorf("player %d wins at %d", winner, tick)
	}
}
