package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A finished storage building raises the cap by PA's amount (BAL-1: +20,000
// metal, +300,000 energy; an energy plant adds nothing); when it dies the cap
// drops and the stored amount is clamped to it.
func TestStorageBuildingRaisesAndLowersCap(t *testing.T) {
	for _, c := range []struct {
		id            protocol.DefID
		metal, energy float64
	}{
		{defs.MetalStorage, 20000, 0},
		{defs.EnergyStorage, 0, 300000},
		{defs.EnergyPlant, 0, 0},
	} {
		id := c.id
		w, base := combatWorld()
		w.Step(nil)
		c0 := w.Players[0].Metal.Capacity
		e0 := w.Players[0].Energy.Capacity
		u := spawn(t, w, id, 1, base)
		u.Built = 1
		w.Step(nil)
		p := &w.Players[0]
		if p.Metal.Capacity-c0 != c.metal || p.Energy.Capacity-e0 != c.energy {
			t.Fatalf("%s: capacity +%v/+%v, want +%v/+%v", id, p.Metal.Capacity-c0, p.Energy.Capacity-e0, c.metal, c.energy)
		}
		p.Metal.Stored, p.Energy.Stored = p.Metal.Capacity, p.Energy.Capacity
		w.removeUnit(u.ID)
		w.Step(nil)
		if p.Metal.Capacity != c0 || p.Energy.Capacity != e0 {
			t.Fatalf("%s: capacity %v/%v after loss, want %v/%v", id, p.Metal.Capacity, p.Energy.Capacity, c0, e0)
		}
		if p.Metal.Stored > c0 || p.Energy.Stored > e0 {
			t.Fatalf("%s: stored %v/%v not clamped to %v/%v", id, p.Metal.Stored, p.Metal.Stored, c0, e0)
		}
	}
}

// MN-2: Config.StartMetal is every player's starting metal. Metal above the
// capacity stays until it is spent, and is not refilled.
func TestStartMetal(t *testing.T) {
	start := func(metal float64) *World {
		cfg := DefaultConfig()
		cfg.Players = 3
		cfg.StartMetal = metal
		return New(cfg)
	}
	for _, c := range []struct{ start, want float64 }{{0, 1500}, {1500, 1500}, {3000, 3000}, {20000, 20000}} {
		w := start(c.start)
		for range 40 {
			w.Step(nil) // idle: 40 ticks of income change nothing
		}
		for _, p := range w.Players {
			if p.Metal.Stored != c.want || p.Metal.Capacity != 1500 || p.Energy.Stored != 45000 {
				t.Errorf("start %v: player %d has %v/%v metal and %v energy, want %v/1500 and 45000",
					c.start, p.ID, p.Metal.Stored, p.Metal.Capacity, p.Energy.Stored, c.want)
			}
		}
	}
	// Storage built under the stockpile makes room for it, and losing that
	// storage does not bring the old allowance back.
	w := start(20000)
	c := w.Unit(w.Players[0].Commander)
	u := w.SpawnUnit(defs.Get(defs.MetalStorage), 1, 1, c.Pos.Norm())
	u.Built = 1
	for range 20 {
		w.Step(nil)
	}
	p := &w.Players[0]
	if p.Metal.Stored <= 20000 || p.Metal.Over != 0 {
		t.Fatalf("with a storage building: %v stored, %v over; want income to add up again", p.Metal.Stored, p.Metal.Over)
	}
	w.removeUnit(u.ID)
	w.Step(nil)
	if p.Metal.Stored != 1500 {
		t.Errorf("after losing it: %v stored, want 1500", p.Metal.Stored)
	}
}
