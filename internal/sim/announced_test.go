package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Everybody sees what sends up satellites, and what moves planets, from the first moment of its site, and nothing
// else that stands beside it.
func TestLaunchersAreAnnounced(t *testing.T) {
	var ids []protocol.DefID
	for i := range defs.All {
		d := &defs.All[i]
		makes := false
		for _, b := range d.Builds {
			b := defs.Get(b)
			makes = makes || b.Layer == protocol.LayerOrbital && b.Kind == protocol.DefUnit
		}
		if makes = makes && d.Kind == protocol.DefStructure; (makes || d.Engine) != d.Announced {
			t.Errorf("%s: announced %v, makes satellites %v, engine %v", d.ID, d.Announced, makes, d.Engine)
		}
		if d.Announced {
			ids = append(ids, d.ID)
			if !defs.Info(d).Announced {
				t.Errorf("%s: the client doesn't know", d.ID)
			}
		}
	}
	for _, id := range ids {
		w := transferWorld(t)
		dir := moonSite(t, w, false) // player 2 has nobody there
		u := w.SpawnUnit(defs.Get(id), 1, MoonID, dir)
		plant := w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, MoonID, dir)
		if u == nil || plant == nil {
			t.Fatalf("setup: no %s", id)
		}
		u.Built = 0.01
		w.Step(nil)
		if got, ok := stateIn(w.SnapshotFor(2), u.ID); !ok || got.Built >= 1 {
			t.Errorf("%s: the enemy sees %+v, %v", id, got, ok)
		}
		if _, ok := stateIn(w.SnapshotFor(2), plant.ID); ok {
			t.Errorf("%s: the enemy sees what stands beside it", id)
		}
	}
}
