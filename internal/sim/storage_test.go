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
