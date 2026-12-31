package main

import (
	"reflect"
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

func testSetup(slots ...client.SlotKind) client.GameSetup {
	st := client.GameSetup{Seed: 7, Planets: 2}
	copy(st.Slots[:], slots)
	return st
}

// Every option of the setup screen reaches the sim.Config.
func TestSetupConfig(t *testing.T) {
	base := setupConfig(testSetup(client.SlotYou, client.SlotAI), true)
	if !base.Landing || base.Seed != 7 || base.Freq != 45 || !base.Moon || !base.Sun || !base.Cliffs || base.Players != 2 || base.StartMetal != 1500 {
		t.Fatalf("base config %+v", base)
	}
	cases := []struct {
		name string
		set  func(*client.GameSetup)
		want func(*sim.Config)
	}{
		{"seed", func(s *client.GameSetup) { s.Seed = 9 }, func(c *sim.Config) { c.Seed = 9 }},
		{"medium", func(s *client.GameSetup) { s.Size = 1 }, func(c *sim.Config) { c.Freq = 64 }},
		{"large", func(s *client.GameSetup) { s.Size = 2 }, func(c *sim.Config) { c.Freq = 80 }},
		{"one planet", func(s *client.GameSetup) { s.Planets = 1 }, func(c *sim.Config) { c.Moon, c.Bodies = false, 1 }},
		{"three planets", func(s *client.GameSetup) { s.Planets = 3 }, func(c *sim.Config) { c.Bodies = 3 }},
		{"all of the usual planets", func(s *client.GameSetup) { s.Planets = sim.UsualBodies }, func(c *sim.Config) { c.Bodies = sim.UsualBodies }},
		{"a new system", func(s *client.GameSetup) { s.New, s.Planets, s.Size = true, 10, 2 }, func(c *sim.Config) {
			sys := planetspec.Generate(7, 10, 2, 2)
			c.Freq, c.Bodies, c.Planet, c.Moons = 80, 10, &sys.Home, sys.All()
		}},
		{"3 players", func(s *client.GameSetup) { s.SetSlot(2, client.SlotAI) }, func(c *sim.Config) { c.Players = 3 }},
		{"4 players", func(s *client.GameSetup) { s.SetSlot(3, client.SlotAI) }, func(c *sim.Config) { c.Players = 4 }},
		{"two against one", func(s *client.GameSetup) {
			s.SetSlot(2, client.SlotAI)
			s.Teams = [client.MaxSlots]uint8{1, 1, 2, 2}
		}, func(c *sim.Config) { c.Players, c.Teams = 3, []uint8{1, 1, 2} }},
		{"a hard AI", func(s *client.GameSetup) { s.Levels[1] = 2 }, func(c *sim.Config) { c.Levels[1] = uint8(ai.Hard) }},
		{"half the income and three times", func(s *client.GameSetup) { s.Rates = [client.MaxSlots]int8{20, -5} }, func(c *sim.Config) { c.Income = []float64{3, 0.5} }},
		{"after 5 minutes", func(s *client.GameSetup) { s.Attack = 1 }, func(c *sim.Config) { c.FirstAttacks = []uint64{0, 6000} }},
		{"a flyer and a rusher", func(s *client.GameSetup) {
			s.SetSlot(2, client.SlotAI)
			s.Styles = [client.MaxSlots]uint8{0, 3, 1, 1}
		}, func(c *sim.Config) { c.Players, c.Styles = 3, []uint8{0, uint8(ai.Flyer), uint8(ai.Rusher)} }},
		{"starts on two planets, the computers away from people", func(s *client.GameSetup) { s.New, s.Planets, s.Starts, s.Land = true, 3, 1<<2, 2 }, func(c *sim.Config) {
			sys := planetspec.Generate(7, 3, 0, 2)
			if !sys.SetStart(3, true) {
				t.Fatal("planet 3 can't be started on")
			}
			c.Freq, c.Bodies, c.Planet, c.Moons, c.Land = 45, 3, &sys.Home, sys.All(), uint8(ai.LandAway)
		}},
		{"watching", func(s *client.GameSetup) { s.SetSlot(0, client.SlotAI) }, func(c *sim.Config) { c.Landing = false }},
		{"double metal", func(s *client.GameSetup) { s.Metal = 1 }, func(c *sim.Config) { c.StartMetal = 3000 }},
		{"bounties", func(s *client.GameSetup) { s.Rules = 1 }, func(c *sim.Config) { c.Bounty = 0.25 }},
		{"sudden death", func(s *client.GameSetup) { s.Rules = 2 }, func(c *sim.Config) { c.SuddenDeath = true }},
		{"both rules", func(s *client.GameSetup) { s.Rules = 3 }, func(c *sim.Config) { c.Bounty, c.SuddenDeath = 0.25, true }},
		{"full storage", func(s *client.GameSetup) { s.Metal = 2 }, func(c *sim.Config) { c.StartMetal = 20000 }},
	}
	for _, c := range cases {
		st, want := testSetup(client.SlotYou, client.SlotAI), base
		want.Levels = slices.Clone(base.Levels)
		c.set(&st)
		c.want(&want)
		for len(want.Levels) < want.Players {
			want.Levels = append(want.Levels, uint8(ai.Normal))
		}
		if got := setupConfig(st, true); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: config %+v, want %+v", c.name, got, want)
		}
	}
}

// The default setup is the same game as before MN-2: same state hash as a
// world from the plain config, whose StartMetal is unset.
func TestSetupDefaultHash(t *testing.T) {
	run := func(cfg sim.Config) uint64 {
		w, g, _ := newMatch(cfg, true)
		for range 400 {
			g.Step(nil)
		}
		return w.Hash()
	}
	cfg := setupConfig(testSetup(client.SlotYou, client.SlotAI), true)
	cfg.Landing = false // G12: nobody plays during it, so there would be nothing to compare
	plain := cfg
	plain.StartMetal = 0
	if a, b := run(cfg), run(plain); a != b {
		t.Errorf("hash %x with the setup's Normal metal, %x without", a, b)
	}
}

// comeDown lets the time pass from the last choice until the commanders are on the ground.
func comeDown(g client.Sim) {
	for range sim.LandingCountdown + sim.LandingDrop {
		g.Step(nil)
	}
}

// A game from the setup screen opens with the landing phase (G12): the AIs
// choose at once, the game waits for the player, and then everybody plays.
func TestSetupLanding(t *testing.T) {
	w, g, _ := newMatch(setupConfig(testSetup(client.SlotYou, client.SlotAI, client.SlotAI), true), true)
	view := playerView(g, true)
	for range 40 {
		g.Step(nil)
	}
	s := view.Snapshot()
	if len(s.Landing.Zones) != 1 {
		t.Fatalf("the player sees %d landing zones, want its own alone", len(s.Landing.Zones))
	}
	if all := w.Snapshot().Landing.Zones; !s.Landing.On || len(s.Units) != 0 || all[0].Chosen || !all[1].Chosen || !all[2].Chosen {
		t.Fatalf("after 2 seconds: landing %v, %d units", s.Landing.On, len(s.Units))
	}
	z := s.Landing.Zones[0]
	at := w.Bodies[0].Terrain.Cells[z.Cells[len(z.Cells)/2]]
	g.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: 1, Pos: at}})
	comeDown(g)
	if s = view.Snapshot(); s.Landing.On || len(s.Units) == 0 || s.Units[0].Pos.Norm().AngleTo(at) > 1e-9 {
		t.Fatal("the commander didn't land where the player chose")
	}
	for range 1200 {
		g.Step(nil)
	}
	built := map[protocol.PlayerID]int{}
	for _, u := range w.Units {
		built[u.Owner]++
	}
	if built[2] < 2 || built[3] < 2 {
		t.Errorf("a minute after landing the AIs own %d and %d things, want more than a commander", built[2], built[3])
	}
}

// Without AIs nobody chooses for the other players, so the game doesn't wait
// for them.
func TestSetupLandingWithoutAI(t *testing.T) {
	w, g, _ := newMatch(setupConfig(testSetup(client.SlotYou, client.SlotAI), true), false)
	z := w.SnapshotFor(1).Landing.Zones[0]
	g.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: 1, Pos: z.Spot}})
	comeDown(g)
	if w.Snapshot().Landing.On {
		t.Fatal("the game waits for a player that isn't there")
	}
}

// With four slots filled, every AI slot plays (it builds) and the human's
// commander is left alone.
func TestThreeAIsPlay(t *testing.T) {
	st := testSetup(client.SlotYou, client.SlotAI, client.SlotAI, client.SlotAI)
	st.Metal = 1
	w, g, _ := newMatch(setupConfig(st, true), true)
	if len(w.Players) != 4 {
		t.Fatalf("%d players, want 4", len(w.Players))
	}
	for _, p := range w.Players {
		if p.Metal.Stored != 3000 {
			t.Errorf("player %d starts with %v metal, want 3000", p.ID, p.Metal.Stored)
		}
	}
	for range 1200 {
		g.Step(nil)
	}
	built := make([]int, 5)
	for _, u := range w.Units {
		if u.Def.ID != defs.Commander {
			built[u.Owner]++
		}
	}
	for id := 1; id <= 4; id++ {
		if (built[id] > 0) != (id > 1) {
			t.Errorf("player %d has %d units and structures after a minute", id, built[id])
		}
	}
}

// The designed planet of the setup screen is the one the match and the
// preview are on.
func TestSetupDesigned(t *testing.T) {
	s := planetspec.Default().System()
	s.Home.Radius = 350
	s.Add(planetspec.Moon{Seed: 3, Radius: 200, Water: 0.1, Relief: 0.05, Metal: 6, Orbit: 1900})
	st := client.GameSetup{Seed: 4, Planets: 2, Slots: [client.MaxSlots]client.SlotKind{client.SlotYou, client.SlotAI}, Design: &s}
	if setupConfig(st, true).Planet != nil {
		t.Error("a design that isn't chosen is used")
	}
	st.Designed = true
	cfg := setupConfig(st, true)
	_, _, terrain := newMatch(cfg, false)
	td, err := sim.Preview(cfg)
	if err != nil || terrain[0].Radius != 350 || !slices.Equal(td.Heights, terrain[0].Heights) {
		t.Errorf("radius %v, preview %v: %v", terrain[0].Radius, td.Radius, err)
	}
	if len(terrain) != 2 || terrain[1].Radius != 200 {
		t.Errorf("%d bodies, want the planet and its own moon", len(terrain))
	}
}

// The host's rules are everybody's in a match over the network.
func TestOnlineRules(t *testing.T) {
	st := testSetup(client.SlotYou, client.SlotAI)
	if c := onlineConfig(st); c.Bounty != 0 || c.SuddenDeath {
		t.Errorf("a normal match has %v, %v", c.Bounty, c.SuddenDeath)
	}
	st.Rules = 3
	if c := onlineConfig(st); c.Bounty != 0.25 || !c.SuddenDeath {
		t.Errorf("both rules are %v, %v", c.Bounty, c.SuddenDeath)
	}
}

// With several planets to start on the computers wait for the player, who goes to another one,
// and with nobody to choose each team starts somewhere at once.
func TestSetupStartsOnPlanets(t *testing.T) {
	st := testSetup(client.SlotYou, client.SlotAI, client.SlotAI)
	st.New, st.Planets, st.Starts, st.Land = true, 3, 1<<1|1<<2, uint8(ai.LandAway)
	for _, useAI := range []bool{true, false} {
		w, g, _ := newMatch(setupConfig(st, true), useAI)
		for range 40 {
			g.Step(nil)
		}
		own := w.SnapshotFor(1).Landing.Zones
		if len(own) < 2 {
			t.Fatalf("the player has %d zones", len(own))
		}
		to := own[len(own)-1]
		g.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdLand, Body: to.Body, Pos: to.Spot}})
		for range 40 {
			g.Step(nil)
		}
		comeDown(g)
		on := w.StartBodies()
		if w.Snapshot().Landing.On || on[0] != to.Body || useAI && (on[1] == to.Body || on[2] == to.Body) {
			t.Errorf("computers %v: landing %v, starts on %v, want %d first", useAI, w.Snapshot().Landing.On, on, to.Body)
		}
	}
	st.SetSlot(0, client.SlotAI)
	st.Teams = [client.MaxSlots]uint8{1, 2, 2}
	seen := map[protocol.BodyID]bool{}
	for seed := range uint64(12) {
		st.Seed = seed
		cfg := setupConfig(st, true)
		if cfg.Landing || len(cfg.StartOn) != 3 || cfg.StartOn[1] != cfg.StartOn[2] {
			t.Fatalf("seed %d: they start on %v", seed, cfg.StartOn)
		}
		seen[cfg.StartOn[0]] = true
	}
	if len(seen) < 2 {
		t.Errorf("in 12 matches the first starts only on %v", seen)
	}
	st.Levels = [client.MaxSlots]uint8{uint8(ai.Easy), uint8(ai.Easy), uint8(ai.Easy)}
	if on := setupConfig(st, true).StartOn; !slices.Equal(on, []protocol.BodyID{1, 1, 1}) {
		t.Errorf("easy ones, who never leave their planet, start on %v", on)
	}
}

// The setup screen's choices are the computers' policies, in their order.
func TestLandChoices(t *testing.T) {
	if n := client.NumLandChoices(); n != int(ai.NumLandPolicies) {
		t.Errorf("%d choices for %d policies", n, ai.NumLandPolicies)
	}
}
