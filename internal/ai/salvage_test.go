package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Short of metal, a fabricator next to a battlefield takes its metal first.
// With plenty, or with an enemy around, it goes on building.
func TestAISalvages(t *testing.T) {
	for _, c := range []struct {
		name   string
		stored float64
		enemy  bool
		want   bool
	}{{"short of metal", 100, false, true}, {"plenty", 1400, false, false}, {"enemy near", 100, true, false}} {
		w := sim.New(sim.DefaultConfig())
		td, _ := w.Terrain(1)
		p := New(1, td)
		cmd := w.Unit(w.Players[0].Commander)
		side := cmd.Pos.Norm().AnyPerp().Norm()
		fab := w.SpawnUnit(defs.Get(defs.BotFabricator), 1, 1, cmd.Pos.Add(side.Scale(40)))
		for i := range 3 {
			w.SpawnUnit(defs.Get(defs.VehicleTank), 2, 1, cmd.Pos.Add(side.Scale(80+float64(10*i)))).Health = 0
		}
		w.Step(nil)
		if c.enemy {
			w.SpawnUnit(defs.Get(defs.VehicleTank), 2, 1, cmd.Pos.Add(side.Scale(130)))
		}
		s := w.SnapshotFor(1)
		if c.enemy {
			s = w.Snapshot()
		}
		if len(s.Wrecks) != 3 {
			t.Fatalf("%s: setup: %d wrecks", c.name, len(s.Wrecks))
		}
		s.Players[0].Metal.Stored = c.stored
		got := false
		for _, o := range p.Think(s) {
			got = got || o.Kind == protocol.CmdReclaim && o.Units[0] == fab.ID
		}
		if got != c.want {
			t.Errorf("%s: salvage %v, want %v", c.name, got, c.want)
		}
	}
}
