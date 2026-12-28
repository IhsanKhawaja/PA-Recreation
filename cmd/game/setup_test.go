package main

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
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
	if base.Seed != 7 || base.Freq != 45 || !base.Moon || !base.Sun || !base.Cliffs || base.Players != 2 || base.StartMetal != 1500 {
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
		{"one planet", func(s *client.GameSetup) { s.Planets = 1 }, func(c *sim.Config) { c.Moon = false }},
		{"three planets", func(s *client.GameSetup) { s.Planets = 3 }, func(c *sim.Config) { c.Bodies = 3 }},
		{"all planets", func(s *client.GameSetup) { s.Planets = client.MaxPlanets }, func(c *sim.Config) { c.Bodies = sim.MaxBodies }},
		{"3 players", func(s *client.GameSetup) { s.SetSlot(2, client.SlotAI) }, func(c *sim.Config) { c.Players = 3 }},
		{"4 players", func(s *client.GameSetup) { s.SetSlot(3, client.SlotAI) }, func(c *sim.Config) { c.Players = 4 }},
		{"watching", func(s *client.GameSetup) { s.SetSlot(0, client.SlotAI) }, func(*sim.Config) {}},
		{"double metal", func(s *client.GameSetup) { s.Metal = 1 }, func(c *sim.Config) { c.StartMetal = 3000 }},
		{"full storage", func(s *client.GameSetup) { s.Metal = 2 }, func(c *sim.Config) { c.StartMetal = 20000 }},
	}
	for _, c := range cases {
		st, want := testSetup(client.SlotYou, client.SlotAI), base
		c.set(&st)
		c.want(&want)
		if got := setupConfig(st, true); got != want {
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
	plain := cfg
	plain.StartMetal = 0
	if a, b := run(cfg), run(plain); a != b {
		t.Errorf("hash %x with the setup's Normal metal, %x without", a, b)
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
