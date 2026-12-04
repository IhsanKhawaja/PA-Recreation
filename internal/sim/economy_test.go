package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ"
)

func TestEconomyStartsFullAndShowsInSnapshot(t *testing.T) {
	w := New(DefaultConfig())
	cmd := defs.Get(defs.Commander)
	w.Step(nil)
	s := w.Snapshot()
	if len(s.Players) != 2 {
		t.Fatalf("players = %d", len(s.Players))
	}
	for _, p := range s.Players {
		if p.Metal.Capacity != cmd.Storage.Metal || p.Energy.Capacity != cmd.Storage.Energy {
			t.Errorf("player %d capacity = %v/%v", p.ID, p.Metal.Capacity, p.Energy.Capacity)
		}
		if p.Metal.Income != cmd.Production.Metal || p.Energy.Income != cmd.Production.Energy {
			t.Errorf("player %d income = %v/%v", p.ID, p.Metal.Income, p.Energy.Income)
		}
		if p.Metal.Stored != p.Metal.Capacity || p.Energy.Stored != p.Energy.Capacity {
			t.Errorf("player %d should start (and stay) full: %v/%v", p.ID, p.Metal.Stored, p.Energy.Stored)
		}
		if p.Metal.Demand != 0 || p.Energy.Demand != 0 {
			t.Errorf("player %d demand = %v/%v, want 0", p.ID, p.Metal.Demand, p.Energy.Demand)
		}
	}
}

func TestUnfinishedUnitsGiveNoIncome(t *testing.T) {
	w := New(DefaultConfig())
	c := w.Unit(w.Players[0].Commander)
	c.Built = 0.5
	w.Step(nil)
	if p := w.Players[0]; p.Metal.Income != 0 || p.Metal.Capacity != 0 || p.Metal.Stored != 0 {
		t.Fatalf("unfinished commander should give nothing: %+v", p.Metal)
	}
}

// Builds are throttled per player: one player's shortage never slows the other.
func TestRunEconomyThrottlesPerPlayer(t *testing.T) {
	w := New(DefaultConfig())
	p1, p2 := &w.Players[0], &w.Players[1]
	p1.Metal.Stored = 0 // player 1 is broke; player 2 has full storage
	req := econ.Request{Metal: 20, Energy: 10, Progress: 0.01}
	w.builds = []BuildJob{
		{Builder: 10, Target: 20, Owner: p1.ID, Req: req},
		{Builder: 11, Target: 21, Owner: p2.ID, Req: req},
		{Builder: 12, Target: 22, Owner: p1.ID, Req: req},
	}
	w.runEconomy()
	// Player 1: commander income 20 metal/s vs demand 40/s, storage empty.
	want := 20.0 / 40
	if f := w.builds[0].Factor; math.Abs(f-want) > 1e-12 {
		t.Errorf("p1 build factor = %v, want %v", f, want)
	}
	if w.builds[0].Factor != w.builds[2].Factor {
		t.Errorf("p1 builds slowed unequally: %v vs %v", w.builds[0].Factor, w.builds[2].Factor)
	}
	if w.builds[1].Factor != 1 {
		t.Errorf("p2 build factor = %v, want 1", w.builds[1].Factor)
	}
	if p1.Metal.Demand != 40 || p2.Metal.Demand != 20 {
		t.Errorf("demand = %v / %v, want 40 / 20", p1.Metal.Demand, p2.Metal.Demand)
	}
	if p1.Metal.Stored != 0 {
		t.Errorf("p1 metal stored = %v, want 0", p1.Metal.Stored)
	}
	if got, want := p2.Metal.Stored, 1500-(20-20)*TickDT; math.Abs(got-want) > 1e-9 {
		t.Errorf("p2 metal stored = %v, want %v", got, want)
	}
	s := w.Snapshot()
	if s.Players[0].Metal.Demand != 40 {
		t.Errorf("snapshot demand = %v, want 40", s.Players[0].Metal.Demand)
	}
}

// Economy state is part of the hash, so a desync in storage is caught.
func TestHashIncludesEconomy(t *testing.T) {
	a, b := New(DefaultConfig()), New(DefaultConfig())
	if a.Hash() != b.Hash() {
		t.Fatal("same config, different hash")
	}
	b.Players[0].Metal.Stored--
	if a.Hash() == b.Hash() {
		t.Fatal("hash ignores stored metal")
	}
}
