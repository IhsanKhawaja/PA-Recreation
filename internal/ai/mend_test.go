package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// A fabricator beside a badly hurt commander heals it; beside one with a few
// scratches it builds.
func TestAIHealsCommander(t *testing.T) {
	for _, c := range []struct {
		left float64
		want bool
	}{{0.4, true}, {0.9, false}} {
		w := sim.New(sim.DefaultConfig())
		td, _ := w.Terrain(1)
		p := New(1, td)
		cmd := w.Unit(w.Players[0].Commander)
		cmd.Health *= c.left
		fab := w.SpawnUnit(defs.Get(defs.BotFabricator), 1, 1, cmd.Pos.Add(cmd.Pos.Norm().AnyPerp().Norm().Scale(40)))
		w.Step(nil)
		got := false
		for _, o := range p.Think(w.SnapshotFor(1)) {
			got = got || o.Kind == protocol.CmdRepair && o.Units[0] == fab.ID && o.Target == cmd.ID
		}
		if got != c.want {
			t.Errorf("commander at %v: heals %v, want %v", c.left, got, c.want)
		}
	}
}
