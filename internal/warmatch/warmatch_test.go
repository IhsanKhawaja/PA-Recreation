package warmatch

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/war"
)

// plan is match n with the first or the second upgrade everywhere.
func plan(n, pick int) war.Plan {
	p := war.Plan{Mission: n, Level: war.Usual}
	for i := range n {
		p.Picks = append(p.Picks, war.Missions[i].Picks[pick])
	}
	return p
}

// Every match can be made, whatever was picked, and begins with what it says.
func TestEveryMatchBegins(t *testing.T) {
	for n := range war.Missions {
		for pick := range 2 {
			p := plan(n, pick)
			g, d, err := New(p)
			if err != nil {
				t.Errorf("match %d: %v", n+1, err)
				continue
			}
			if got := len(g.Players); got != p.Players() {
				t.Errorf("match %d has %d players", n+1, got)
			}
			want := map[string]int{"sky": 3, "clock": 1}[p.Match().ID]
			if len(g.Targets) != want || g.Left() != want {
				t.Errorf("match %d has %d targets, want %d", n+1, len(g.Targets), want)
			}
			for g.Landing() {
				d.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: 1, Pos: g.StartPositions()[0]}})
			}
			d.Step(nil)
			s := g.SnapshotFor(1)
			units := map[protocol.DefID]int{}
			for _, u := range s.Units {
				if u.Owner == 1 {
					units[u.Def]++
				}
			}
			t.Logf("match %d, picks %v: %v", n+1, p.Picks, units)
			if units[defs.Commander] != 1 {
				t.Errorf("match %d: no commander", n+1)
			}
			if p.Has("vanguard") && (units[defs.BotRaider] != 8 || units[defs.BotFabricator] != 1) {
				t.Errorf("match %d: the vanguard is %v", n+1, units)
			}
			if p.Has("stores") && s.Players[0].Metal.Stored < 9000 {
				t.Errorf("match %d: %v metal", n+1, s.Players[0].Metal.Stored)
			}
		}
	}
}

// What is won opens what it says, and nothing else does.
func TestGroups(t *testing.T) {
	need := func(id protocol.DefID, want ...war.Group) {
		t.Helper()
		if got := groupsOf(defs.Get(id)); !slices.Equal(got, want) {
			t.Errorf("%s needs %v, want %v", id, got, want)
		}
	}
	for _, id := range []protocol.DefID{defs.Commander, defs.MetalExtractor, defs.EnergyPlant, defs.DefenseTurret, defs.AATurret, defs.OrbitTurret, defs.Radar, defs.Artillery, defs.BotFactory, defs.BotRaider} {
		need(id)
	}
	need(defs.VehicleFactory, war.Vehicles)
	need(defs.NavalFactory, war.Ships)
	need(defs.AirFactory, war.Aircraft)
	need(defs.AdvBotFactory, war.Advanced)
	need(defs.AdvVehicleFactory, war.Vehicles, war.Advanced)
	need(defs.AdvExtractor, war.Advanced)
	need(defs.OrbitalLauncher, war.Orbital)
	need(defs.Teleporter, war.Orbital)
	need(defs.UnitCannon, war.Orbital, war.Advanced)
	need(defs.NukeLauncher, war.Missiles, war.Advanced)
	need(defs.BotTitanFrame, war.Titans, war.Advanced)
	need(defs.PlanetBreaker, war.Titans, war.Advanced)
	// The first match has bots and what a base needs.
	g, _, _ := New(plan(0, 0))
	for _, d := range g.CatalogFor(1) {
		if d.ID == defs.Commander {
			t.Log("the commander builds", d.Builds)
			if !slices.Contains(d.Builds, defs.BotFactory) || slices.Contains(d.Builds, defs.VehicleFactory) || slices.Contains(d.Builds, defs.AirFactory) {
				t.Error("the wrong menu")
			}
		}
	}
}

// ends plays g without any computer player until it is over or tick most.
func ends(t *testing.T, g *Game, most uint64) (winner protocol.PlayerID, tick uint64) {
	t.Helper()
	for g.Tick() < most {
		g.Step(nil)
		if over, w, at := g.GameOver(); over {
			return w, at
		}
	}
	return 0, 0
}

func TestHoldIsWonByTheClock(t *testing.T) {
	g, _, err := New(plan(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if w, at := ends(t, g, 20000); w != 1 || at < 14400 || at > 14410 {
		t.Errorf("player %d wins at tick %d, want 1 at 14,400", w, at)
	}
}

// Without its targets the enemy gives up, and as long as one stands it doesn't.
func TestTargets(t *testing.T) {
	for _, n := range []int{3, 4} {
		g, _, err := New(plan(n, 1))
		if err != nil {
			t.Fatal(err)
		}
		for i, tg := range g.Targets {
			g.Step(nil)
			g.Step(nil)
			if over, _, _ := g.GameOver(); over || !g.Stands(i) {
				t.Fatalf("match %d is over with %d targets left", n+1, g.Left())
			}
			g.Unit(tg.ID).Health = 0
		}
		if w, _ := ends(t, g, 20); w != 1 || g.Left() != 0 {
			t.Errorf("match %d isn't won without its targets", n+1)
		}
	}
}

// When the clock has run down a missile takes the player's commander, who only
// stood there. One who walks away as soon as it aims lives on.
func TestClock(t *testing.T) {
	for _, away := range []bool{false, true} {
		g, _, err := New(plan(4, 0))
		if err != nil {
			t.Fatal(err)
		}
		until := uint64(24000)
		for g.Tick() <= until {
			g.Step(nil)
		}
		if over, _, _ := g.GameOver(); over {
			t.Fatal("over before its time")
		}
		c := g.Unit(g.Player(1).Commander)
		if away {
			f := g.frame(1, c.Pos.Norm(), g.Unit(g.Player(2).Commander).Pos.Norm())
			at, _ := f.walkable(f.at(-300, -300), 200)
			g.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdMove, Units: []protocol.EntityID{c.ID}, Body: 1, Pos: at}})
		}
		launched := false
		w, at := protocol.PlayerID(0), uint64(0)
		for g.Tick() < until+3000 && at == 0 {
			g.Step(nil)
			launched = launched || len(g.Projectiles) > 0
			if over, who, tick := g.GameOver(); over {
				w, at = who, tick
			}
		}
		if !launched {
			t.Fatal("nothing was launched")
		}
		t.Logf("away %v: player %d wins at %d", away, w, at)
		if away && at != 0 || !away && w != 2 {
			t.Errorf("away %v: player %d wins at tick %d", away, w, at)
		}
	}
}

// Who does nothing loses every match. In the first nothing happens to them for as
// long as the mission says.
func TestNobodyWinsAsleep(t *testing.T) {
	for n := range war.Missions {
		t.Run(war.Missions[n].ID, func(t *testing.T) {
			t.Parallel()
			g, d, err := New(plan(n, 0))
			if err != nil {
				t.Fatal(err)
			}
			for g.Tick() < 30*minute {
				d.Step(nil)
				if over, who, at := g.GameOver(); over {
					if who == 0 || g.Player(who).Team == 1 {
						t.Errorf("player %d wins at tick %d", who, at)
					}
					if n == 0 && at < 10*minute {
						t.Errorf("lost at tick %d, before the enemy is to attack", at)
					}
					return
				}
			}
			t.Error("still standing after half an hour")
		})
	}
}

// Somebody with slow hands wins the first match.
func TestFirstMatchIsEasy(t *testing.T) {
	g, d, err := New(plan(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	s := g.Stand(d, 20, 8)
	over, who, at := false, protocol.PlayerID(0), uint64(0)
	for g.Tick() < 30*minute && !over {
		s.Step()
		over, who, at = g.GameOver()
	}
	if who != 1 {
		t.Errorf("player %d wins at tick %d", who, at)
	}
}

// The war's slow enemies are easy ones, as it was tuned with, and never the setup screen's Casual.
func TestNoEnemyIsCasual(t *testing.T) {
	for _, m := range war.Missions {
		for _, e := range m.Enemies {
			for _, l := range war.Levels {
				if float64(e.Income*l.Income) == ai.CasualIncome && (e.Easy || l.Easy) {
					t.Errorf("%s at %s makes %g", m.ID, l.Name, ai.CasualIncome)
				}
			}
		}
	}
}
