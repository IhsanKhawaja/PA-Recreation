package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A finished storage building raises the cap; when it dies the cap drops and
// the stored amount is clamped to it.
func TestStorageBuildingRaisesAndLowersCap(t *testing.T) {
	for _, id := range []protocol.DefID{defs.MetalStorage, defs.EnergyStorage} {
		d := defs.Get(id)
		w, base := combatWorld()
		w.Step(nil)
		c0 := w.Players[0].Metal.Capacity
		e0 := w.Players[0].Energy.Capacity
		u := spawn(t, w, id, 1, base)
		u.Built = 1
		w.Step(nil)
		p := &w.Players[0]
		if p.Metal.Capacity-c0 != d.Storage.Metal || p.Energy.Capacity-e0 != d.Storage.Energy {
			t.Fatalf("%s: capacity +%v/+%v, want +%+v", id, p.Metal.Capacity-c0, p.Energy.Capacity-e0, d.Storage)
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
